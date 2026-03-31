package factory

const (
	LetsEncryptSP = "Let's Encrypt"
)

// LetsEncryptServiceManager Let's Encrypt 服务管理器
type LetsEncryptServiceManager struct{}

func (manager *LetsEncryptServiceManager) ServiceProvider() string {
	return LetsEncryptSP
}
