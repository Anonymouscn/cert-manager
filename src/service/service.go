package service

// IServiceManager 服务管理器
type IServiceManager interface {
	ServiceProvider() string // 获取 (三方) 服务提供商
}
