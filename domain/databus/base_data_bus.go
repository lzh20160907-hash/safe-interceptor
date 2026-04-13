package databus

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"safe-interceptor/common/consts"
	"safe-interceptor/common/utils/chainutil"
	"safe-interceptor/common/utils/convertutil"
	"safe-interceptor/common/utils/readerutil"
	"safe-interceptor/domain/rule/rulehandler"
	"safe-interceptor/infrastructure/redis"
	"safe-interceptor/model"
	"sort"
	"strings"
	"sync"
)

// DoDataBusInit 初始化数据总线
func DoDataBusInit(ctx context.Context, dataBus IBaseDataBus) error {
	chain := chainutil.NewHandlerChainWithoutBus(
		chainutil.WithName("初始化数据总线"),
		chainutil.WithPrintOnExec(true),
	).
		AddSimpleHandler(dataBus.initParam, "initParam").
		AddSimpleHandler(dataBus.initSceneParam, "initSceneParam")

	err := chain.Start(ctx)
	if err != nil {
		return err
	}

	return nil
}

// ===========================================基础数据总线实现===========================================

func (base *BaseDataBus) initParam(ctx context.Context) error {
	// 初始化锁
	base.featureDataMutex = new(sync.RWMutex)
	base.resultDataMutex = new(sync.RWMutex)
	return nil
}

func (base *BaseDataBus) initSceneParam(ctx context.Context) error {
	// 1.读取业务线对应配置
	productStr, err := readerutil.ReadConfig(consts.ConfigPath, consts.ConfigNameProductConfig, string(base.ProductId))
	if err != nil {
		log.Fatalf("读取业务线对应配置失败")
		return err
	}

	// 2.读取业务线对应拦截场景配置
	config, err := readerutil.ReadConfig(consts.ConfigPath, consts.ConfigNameProductSceneConfig, productStr)
	if err != nil {
		log.Fatalf("读取业务线对应拦截场景配置失败")
		return err
	}
	productScene := &model.ProductScene{}
	err = json.Unmarshal([]byte(config), productScene)
	if err != nil {
		log.Fatalf("读取业务线对应拦截场景配置失败")
		return err
	}

	// 3.匹配拦截场景对应的拦截策略
	var strategyConfig []*model.StrategyConfig
	for _, scene := range productScene.Scenes {
		if scene.SceneType == base.SceneType {
			strategyConfig = scene.StrategyConfig
			break
		}
	}
	if strategyConfig == nil {
		log.Printf("匹配拦截场景对应的拦截策略失败")
		return fmt.Errorf("匹配拦截场景对应的拦截策略失败||sceneType=%v", base.SceneType)
	}

	// 4.过滤策略
	filterStrategies := make(map[string]*model.StrategyConfig)
	for priority, strategy := range strategyConfig {
		// 灰度判断
		allow := true
		if allow {
			strategy.Priority = priority
			filterStrategies[strategy.StrategyId] = strategy
		}
		// log留痕
	}
	if len(filterStrategies) == 0 {
		return fmt.Errorf("没有可用的策略")
	}

	base.StrategyConfig = filterStrategies
	return nil
}

func (base *BaseDataBus) initStrategyParam(ctx context.Context) error {
	var strategies []*model.Strategy

	// 1.遍历加载所有策略的详细配置
	for _, cur := range base.StrategyConfig {
		strategyConf, err := readerutil.ReadConfig(consts.ConfigPath, consts.ConfigNameStrategyConfig, cur.StrategyId)
		if err != nil {
			log.Printf("读取策略失败")
			continue
		}

		strategy := &model.Strategy{}
		err = json.Unmarshal([]byte(strategyConf), strategy)
		if err != nil {
			log.Printf("反序列化策略失败")
			continue
		}

		strategies = append(strategies, strategy)
	}

	// 2.判断策略数
	if len(strategies) == 0 {
		return fmt.Errorf("策略数为0")
	}

	// 3.策略优先级排序，其实暂时无用
	sort.SliceStable(strategies, func(i, j int) bool {
		return base.StrategyConfig[strategies[i].StrategyId].Priority < base.StrategyConfig[strategies[j].StrategyId].Priority
	})

	base.Strategies = strategies

	return nil
}

func (base *BaseDataBus) initFeatureVariables(ctx context.Context) error {
	// 1.根据数据源dataSource进行规则分组
	dataSourceGroup := map[string][]*model.Rule{}
	for _, strategy := range base.Strategies {
		for _, rule := range strategy.Rules {
			if rule.RuleType == consts.RuleTypeExpression {
				continue
			}

			rules, exist := dataSourceGroup[rule.DataSource]
			if !exist {
				var ruleList []*model.Rule
				ruleList = append(ruleList, rule)
				dataSourceGroup[rule.DataSource] = ruleList
			} else {
				dataSourceGroup[rule.DataSource] = append(rules, rule)
			}
		}
	}

	// 2.提取出规则的特征key（featureKey），根据数据源进行分组
	// 自定义规则数组
	ruleWithHandlers := make([]*model.Rule, 0)
	// 分组
	base.FeaturesVariables = make(map[string][]string)
	for dataSource, ruleList := range dataSourceGroup {
		var featureKeys []string

		for _, rule := range ruleList {
			if rule.RuleType == consts.RuleTypeHandler {
				// 自定义规则
				ruleWithHandlers = append(ruleWithHandlers, rule)
			} else if rule.RuleType == consts.RuleTypeGeneral {
				// 普通规则
				featureKeys = append(featureKeys, dataSource)
			}
		}

		if len(featureKeys) != 0 {
			base.FeaturesVariables[dataSource] = featureKeys
		}
	}

	// 自定义规则保存，后续单独处理
	base.RulesWithHandlers = ruleWithHandlers
	return nil
}

func (base *BaseDataBus) initDependencyData(ctx context.Context) error {
	// 1.按照dataSource分组并发获取普通特征结果
	var wg sync.WaitGroup
	for dataSource, featureKeys := range base.FeaturesVariables {
		wg.Add(1)
		go func(ds string, fks []string) {
			defer wg.Done()
			switch ds {
			case consts.DataSourceUfs:
			case consts.DataSourceMysql:
			case consts.DataSourceRedis:
				err := base.buildRedisFeatureValue(ctx, fks)
				if err != nil {

				}
			}
		}(dataSource, featureKeys)
	}
	wg.Wait()

	// 2.获取自定义特征结果
	err := base.initHandlerFeatureValues(ctx)
	if err != nil {
		return err
	}

	return nil
}

// initHandlerFeatureValues 获取自定义特征结果
func (base *BaseDataBus) initHandlerFeatureValues(ctx context.Context) error {
	if base.FeaturesVariables == nil || len(base.FeaturesVariables) == 0 {
		return nil
	}

	// 放已经执行过的handler，用于去重
	handlerNameMap := make(map[string]string)

	// 遍历自定义规则，挨个处理
	for _, rule := range base.RulesWithHandlers {
		// 1.校验handler
		if rule.Handlers == "" {
			return fmt.Errorf("自定义规则handler异常")
		}

		// 2.handlers + 参数 进行去重，避免重复执行
		_, exist := handlerNameMap[rule.Handlers+"##"+rule.RuleParams]
		if exist {
			continue
		}

		// 3.拆分handler，规则允许定义多个handler
		handlerNames := strings.Split(rule.Handlers, ".")

		// 4.遍历handler，挨个执行
		for _, handlerName := range handlerNames {
			// 从工厂获取对应的实例
			handler, err := rulehandler.GetHandler(handlerName)
			if err != nil {
				return err
			}
			// 校验handler是否支持处理
			support := handler.Support(ctx, rule)
			if !support {
				return fmt.Errorf("当前自定义规则的handler不支持处理")
			}

			// 执行处理
			err, featureValue := handler.DoHandle(ctx, rule, base.FeatureValues)
			if err != nil {
				return err
			}

			// 处理成功，追加到特征结果中
			err = base.appendFeatureResult(ctx, rule.DataSource, featureValue)
			if err != nil {
				return err
			}
		}

		// 5.记录已处理过，用于去重
		handlerNameMap[rule.Handlers+"##"+rule.RuleParams] = rule.Handlers
	}

	return nil
}

func (base *BaseDataBus) initSysFeature(ctx context.Context) error {
	sysFeatureMap := make(map[string]interface{})
	// 时间特征...

	err := base.appendFeatureResult(ctx, consts.DataSourceSys, sysFeatureMap)
	if err != nil {
		return err
	}
	return nil
}

func (base *BaseDataBus) AppendResultData(ctx context.Context, result string) error {
	base.resultDataMutex.Lock()
	defer base.resultDataMutex.Unlock()

	base.ResultData = append(base.ResultData, result)
	return nil
}

func (base *BaseDataBus) appendFeatureResult(ctx context.Context, dataSource string, data map[string]interface{}) error {
	// 1.并发获取特征值，可能导致并发问题，追加特征结果时加锁
	base.featureDataMutex.Lock()
	defer base.featureDataMutex.Unlock()

	// 2.追加特征结果
	if base.FeatureValues == nil {
		// 未初始化
		base.FeatureValues = map[string]map[string]interface{}{
			dataSource: data,
		}
	} else {
		// 已初始化
		if featureValueMap, ok := base.FeatureValues[dataSource]; !ok {
			base.FeatureValues[dataSource] = data
		} else {
			base.FeatureValues[dataSource] = convertutil.MergeMaps(featureValueMap, data)
		}
	}

	return nil
}

// ===========================================加载各个数据源===========================================

// 获取请求参数特征值
func (base *BaseDataBus) buildReqFeature(ctx context.Context, req interface{}) error {
	reqMap := convertutil.StructToMap(req)
	err := base.appendFeatureResult(ctx, consts.DataSourceReq, reqMap)
	if err != nil {
		log.Printf("请求参数特征化失败")
		return err
	}

	return nil
}

// buildRedisFeatureValue 初始化redis特征值
func (base *BaseDataBus) buildRedisFeatureValue(ctx context.Context, featureKeys []string) error {
	redisFeatureValue := make(map[string]interface{})
	placeholderMap := base.getRedisPlaceholderMap(ctx)

	// feature格式：redis操作类型.key.参数1.参数2
	// 参数1和参数2为占位符，需要从placeholderMap中获取，拼接参数后：key_参数1_参数2
	for _, feature := range featureKeys {
		if strings.TrimSpace(feature) == "" {
			return fmt.Errorf("initDependencyData||buildRedisFeatureValue||redis feature is empty,featureKeys=%v", featureKeys)
		}

		parts := strings.Split(feature, ".")
		if len(parts) < 2 {
			return fmt.Errorf("initDependencyData||buildRedisFeatureValue||redis feature format error,feature=%v", feature)
		}
		// redis操作类型
		operate := parts[0]
		if strings.TrimSpace(operate) == "" {
			return fmt.Errorf("initDependencyData||buildRedisFeatureValue||redis operate is empty,feature=%v", feature)
		}
		// key
		cacheKey := parts[1]
		if strings.TrimSpace(cacheKey) == "" {
			return fmt.Errorf("initDependencyData||buildRedisFeatureValue||redis key is empty,feature=%v", feature)
		}

		if len(parts) > 2 {
			// 需要拼接的参数
			paramKey := parts[2:]

			// 拼接参数
			for i := 0; i < len(paramKey); i++ {
				paramValue, exist := placeholderMap[paramKey[i]]
				if !exist {
					return fmt.Errorf("initDependencyData||buildRedisFeatureValue||redis placeholder not exist,feature=%v,placeholderMap=%v", feature, placeholderMap)
				}

				cacheKey = cacheKey + "_" + paramValue
			}
		}

		switch operate {
		case consts.RedisOperateExist:
			exists, err := redis.Exists(ctx, cacheKey)
			if err != nil {
				return err
			}
			if exists {
				redisFeatureValue[feature] = consts.RedisCacheExist
			} else {
				redisFeatureValue[feature] = consts.RedisCacheNotExist
			}
		}
	}

	err := base.appendFeatureResult(ctx, consts.DataSourceRedis, redisFeatureValue)
	if err != nil {
		return err
	}
	return nil
}

// getRedisPlaceholderMap 获取redis替换key占位符的参数map
func (base *BaseDataBus) getRedisPlaceholderMap(ctx context.Context) map[string]string {
	return make(map[string]string)
}
