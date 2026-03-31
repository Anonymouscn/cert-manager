package bootstrap

import (
	"fmt"
	"os"

	"github.com/Anonymouscn/cert-manager/src/api/constant"
	"github.com/Anonymouscn/cert-manager/src/api/provider"
	"github.com/Anonymouscn/cert-manager/src/api/router"
	"gopkg.in/yaml.v3"
)

// Init 初始化默认 HttpServer
func Init() (err error) {
	// 初始化 app 配置
	InitAppConfig()
	config := provider.AppConfig
	if config.Server == nil {
		err = fmt.Errorf("illegal application config")
		return
	}
	// 初始化中间件
	//InitGormConfig()
	//provider.InitMonitorRedis()
	// 初始化 web 服务
	server := CreateHTTPServer(provider.AppConfig.Server, router.CreateRouter())
	err = server.Run()
	return
}

// InitAppConfig 初始化 app 配置
func InitAppConfig() {
	if _, err := os.Stat(constant.ConfigFilePath); err != nil {
		if os.IsNotExist(err) {
			panic("app config file not found")
		}
		panic(fmt.Sprintf("unknown error: %v", err))
	}
	config, err := os.ReadFile(constant.ConfigFilePath)
	if err != nil {
		panic(fmt.Sprintf("read config file error: %v", err))
	}
	if err := yaml.Unmarshal(config, &provider.AppConfig); err != nil {
		panic(fmt.Sprintf("map config error: %v", err))
	}
}
