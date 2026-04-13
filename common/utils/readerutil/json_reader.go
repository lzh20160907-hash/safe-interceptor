package readerutil

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
)

// ReadConfig 读取配置文件中指定key的配置值
// configDir: 配置文件目录
// configFile: 配置文件名（不含.json后缀）
// key: 配置key（字符串格式，如"15", "3", "0"）
// 返回: 配置值（字符串）和可能的错误
func ReadConfig(configDir, configFile, key string) (string, error) {
	// 构建配置文件完整路径
	configPath := filepath.Join(configDir, configFile+".json")

	// 检查配置文件是否存在
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return "", fmt.Errorf("配置文件不存在: %s", configPath)
	}

	// 读取配置文件内容
	fileContent, err := ioutil.ReadFile(configPath)
	if err != nil {
		return "", fmt.Errorf("读取配置文件失败: %v", err)
	}

	// 解析JSON配置文件
	var configMap map[string]string
	if err := json.Unmarshal(fileContent, &configMap); err != nil {
		return "", fmt.Errorf("解析JSON配置文件失败: %v", err)
	}

	// 获取指定key的配置值
	value, exists := configMap[key]
	if !exists {
		return "", fmt.Errorf("配置key不存在: %s", key)
	}

	return value, nil
}

// ReadConfigIntKey 使用整数key读取配置
func ReadConfigIntKey(configDir, configFile string, key int) (string, error) {
	// 将整数key转换为字符串
	keyStr := fmt.Sprintf("%d", key)
	return ReadConfig(configDir, configFile, keyStr)
}

// ReadAllConfig 读取整个配置文件的所有配置项
func ReadAllConfig(configDir, configFile string) (map[string]string, error) {
	// 构建配置文件完整路径
	configPath := filepath.Join(configDir, configFile+".json")

	// 检查配置文件是否存在
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("配置文件不存在: %s", configPath)
	}

	// 读取配置文件内容
	fileContent, err := ioutil.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %v", err)
	}

	// 解析JSON配置文件
	var configMap map[string]string
	if err := json.Unmarshal(fileContent, &configMap); err != nil {
		return nil, fmt.Errorf("解析JSON配置文件失败: %v", err)
	}

	return configMap, nil
}

// ListConfigFiles 列出指定目录下的所有JSON配置文件
func ListConfigFiles(configDir string) ([]string, error) {
	// 检查配置目录是否存在
	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("配置目录不存在: %s", configDir)
	}

	// 读取目录内容
	files, err := ioutil.ReadDir(configDir)
	if err != nil {
		return nil, fmt.Errorf("读取配置目录失败: %v", err)
	}

	// 筛选JSON配置文件
	var configFiles []string
	for _, file := range files {
		if !file.IsDir() && filepath.Ext(file.Name()) == ".json" {
			// 移除.json后缀
			configName := file.Name()[:len(file.Name())-5]
			configFiles = append(configFiles, configName)
		}
	}

	return configFiles, nil
}

// ValidateConfigFile 验证配置文件格式是否正确
func ValidateConfigFile(configDir, configFile string) error {
	_, err := ReadAllConfig(configDir, configFile)
	return err
}
