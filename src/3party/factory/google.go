package factory

const (
	GoogleSP = "Google"
)

// GoogleServiceManager 谷歌服务管理器
type GoogleServiceManager struct{}

func (manager *GoogleServiceManager) ServiceProvider() string {
	return GoogleSP
}
