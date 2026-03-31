package factory

import alidns "github.com/alibabacloud-go/alidns-20150109/v5/client"

const (
	AlibabaSP = "Alibaba"
)

// AlibabaServiceManager 阿里服务管理器
type AlibabaServiceManager struct{}

func (manager *AlibabaServiceManager) ServiceProvider() string {
	return AlibabaSP
}

// AlibabaCertificateManager 阿里证书管理器
type AlibabaCertificateManager struct {
	*AlibabaServiceManager
}

// AlibabaDNSManager 阿里 DNS 管理器
type AlibabaDNSManager struct {
	*alidns.Client
	*AlibabaServiceManager
}
