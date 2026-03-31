package cert

import (
	"context"

	"github.com/Anonymouscn/cert-manager/src/service"
)

// ICertificateManager 证书管理器
type ICertificateManager interface {
	service.IServiceManager
	CertificateAuthority() []string // 获取证书颁发机构
	ApplyCertificate(               // 申请证书
		ctx context.Context, params *ApplyCertificateParams) (
		*ApplyCertificateResult, error)
	GetCertificateList( // 获取证书列表
		ctx context.Context, params *GetCertificateListParams) (
		*GetCertificateListResult, error)
	CancelAuditCertificate( // 取消证书审核
		ctx context.Context, params *CancelAuditCertificateParams) (bool, error)
	CheckCertificateDomainVerification( // 检查证书认证状态
		ctx context.Context, params *CheckCertificateDomainVerificationParams) (
		*CheckCertificateDomainVerificationResult, error)
	GetDownloadCertificateUrl( // 获取证书下载链接
		ctx context.Context, params *GetDownloadCertificateUrlParams) (
		*GetDownloadCertificateUrlResult, error)
	DeleteCertificate( // 删除证书
		ctx context.Context, params *DeleteCertificateParams) (bool, error)
	RevokeCertificate( // 吊销证书
		ctx context.Context, params *RevokeCertificateParams) (
		*RevokeCertificateResult, error)
}
