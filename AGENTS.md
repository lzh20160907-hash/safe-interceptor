# Safe-Interceptor 项目文档

## 项目概述

Safe-Interceptor 是一个基于 Go 语言开发的拦截器系统，主要用于处理业务场景下的安全拦截、规则执行和动作触发。该项目采用领域驱动设计（DDD）架构，专注于高性能、可维护的后端服务开发。核心业务场景包括乘客叫车订单拦截（如 SfcPassengerCallingOrder），通过策略、规则和动作的组合实现动态拦截逻辑。

项目技术栈：
- **语言**: Go
- **框架**: Gin (或 Echo)
- **ORM**: GORM (或 xorm)
- **数据库**: MySQL
- **缓存**: Redis
- **认证**: JWT
- **架构**: RESTful API、微服务
- **其他**: Viper (配置管理)、链式处理 (chainutil)

项目遵循 Go 官方最佳实践、Go 谚语和标准项目目录结构，强调简洁、高效、可维护的代码。

## 核心架构

项目采用分层架构，结合 DDD 思想，将业务逻辑分为多个层次：

1. **应用层 (Application)**: 负责业务流程编排，包括服务 (service) 和装配器 (assembler)。
2. **领域层 (Domain)**: 核心业务逻辑，包括动作 (action)、数据总线 (databus)、引擎 (engine)、规则 (rule)、策略 (strategy)。
3. **基础设施层 (Infrastructure)**: 外部依赖，如配置 (conf)、Redis 初始化。
4. **公共层 (Common)**: 共享组件，包括建议 (advice)、常量 (consts)、工具 (utils)。
5. **模型层 (Model)**: 数据模型定义。
6. **请求响应层 (ReqResp)**: API 请求和响应结构。

整体架构图（简化）：

```
[Controller] -> [Application/Service] -> [Domain] -> [Infrastructure]
     |              |                      |              |
   API接口       业务编排               核心逻辑       外部服务
```

## 模块职责

### 1. Application (应用层)
- **assembler**: 数据装配器，负责请求/响应数据的转换和组装。
- **service**: 业务服务层，编排业务流程。例如，`SfcPassengerCallingOrder` 服务处理乘客叫车订单拦截。

### 2. Common (公共层)
- **advice**: 建议处理器，包括默认处理器、错误建议等，用于统一错误处理和日志记录。
- **consts**: 常量定义，包括错误常量、公共日志常量。
- **utils**: 工具类，包括链式处理 (chainutil)、转换工具 (convertutil)、占位符替换 (placeholderutil)、公共日志 (publiclogutil)、JSON 读取 (readerutil)。

### 3. Conf (配置层)
- 配置文件，如 `app.dev.toml`，使用 Viper 管理配置。
- Mock 配置文件，如 `assets/mock/product_config.json`、`assets/mock/product_scene_config.json`、`assets/mock/strategy_config.json`，用于开发和测试环境的配置模拟。

### 4. Controller (控制器层)
- API 控制器，处理 HTTP 请求，调用应用层服务。

### 5. Domain (领域层)
- **action**: 动作服务和执行器，负责执行拦截后的动作（如异步通知、数据修改）。
- **databus**: 数据总线，管理数据初始化、特征变量加载和结果追加。核心接口 `IBaseDataBus` 定义了数据总线的生命周期方法。
- **engine**: 规则引擎，负责规则评估（如使用 go-valuate 库）。
- **rule**: 规则服务和处理器，定义和执行自定义规则。
- **strategy**: 策略服务和执行器，执行策略逻辑，结合规则和动作。

### 6. Infrastructure (基础设施层)
- **conf/viper**: 配置初始化，使用 Viper 加载配置。
- **redis**: Redis 连接和初始化。

### 7. Model (模型层)
- 数据模型定义，如 `Action`、`Rule`、`Scene`、`Strategy`。

### 8. ReqResp (请求响应层)
- 请求和响应结构定义，如 `SfcPassengerCallingOrderReq` 和 `SfcPassengerCallingOrderResp`。

## 数据流

以 `SfcPassengerCallingOrder` 服务为例，数据流如下：

1. **请求接收**: Controller 接收 HTTP 请求，调用 `SfcPassengerCallingOrder` 服务。
2. **参数验证**: 服务层验证请求参数（当前代码中注释为“1.参数验证”，但未实现）。
3. **初始化数据总线**: 调用 `databus.NewSfcPassengerCallingOrderDataBus`，初始化 `BaseDataBus`。数据总线通过链式处理器 (`chainutil`) 执行初始化步骤：
    - `initParam`: 初始化锁和基础参数。
    - `initSceneParam`: 读取产品配置、场景配置，匹配策略。
    - 后续步骤包括 `initStrategyParam`、`initFeatureVariables`、`initDependencyData`、`initSysFeature`。
4. **执行策略**: 调用 `strategy.NewStrategyService`，使用默认执行器执行策略。策略基于规则评估，决定是否触发。
5. **执行动作**: 调用 `action.NewActionService`，执行命中策略对应的动作（如异步处理、数据追加）。
6. **构建响应**: 返回 `SfcPassengerCallingOrderResp`。

数据总线 (`BaseDataBus`) 管理特征数据 (`FeatureValues`) 和结果数据 (`ResultData`)，支持并发安全（使用读写锁）。

## 开发规范

项目遵循以下 Go 开发规范，确保代码质量和一致性：

### 1. 代码格式和风格
- 严格遵循 Go 官方语法规范，使用 `gofmt` 和 `goimports` 格式化。
- 缩进使用 4 个空格。
- 命名使用有意义的英文，避免拼音、无意义缩写。遵循 Go 命名规范：小写开头为包级私有，大写开头为导出。

### 2. 错误处理
- 禁止忽略错误（不使用 `_` 丢弃错误）。
- 业务逻辑中禁止使用 `panic`，统一返回 `error`。
- 在合适位置打印日志，便于排查问题。

### 3. 注释规范
- 遵循 Go doc 风格，为导出函数、结构体、接口编写清晰注释，说明功能、参数、返回值。
- 复杂业务逻辑添加行内注释，避免冗余注释。

### 4. 项目结构
- 遵循 Go 标准项目布局：`cmd`、`internal`、`pkg`、`api`、`config` 等（项目中体现为 `application`、`domain` 等）。
- 不随意打乱目录逻辑。

### 5. API 开发
- 遵循 RESTful 规范。
- 统一 JSON 响应格式（如包含 `code`、`message`、`data` 字段）。
- 对接口入参进行严格校验，避免非法参数传入业务层。

### 6. 依赖管理
- 合理使用依赖注入，降低耦合，便于单元测试。

### 7. 性能与安全
- 避免不必要的内存分配（如使用 `sync.Pool`、避免频繁创建切片）。
- 敏感数据（如密码、token）需加密处理，不硬编码密钥、数据库地址等。

### 8. 设计模式
- 按需使用合适的设计模式（如单例、工厂、装饰器），避免过度设计。

### 9. 单元测试
- 核心业务逻辑、工具函数需生成对应的单元测试，使用 Go 内置 `testing` 包。
- 确保代码可测试、无明显 bug。

### 10. 其他
- 偏好简洁、易读、可维护、高性能的代码。
- 拒绝冗余、晦涩、不规范的写法。

## 后续扩展

- **配置管理**: 使用 Viper 和 JSON 配置文件，支持产品线、场景、策略的动态配置。
- **规则引擎**: 集成 go-valuate，支持表达式评估。
- **异步处理**: 动作支持异步执行。
- **监控与日志**: 集成公共日志工具，便于追踪和调试。

此文档作为项目问答的上下文参考，如有疑问，可基于此文档进一步讨论。