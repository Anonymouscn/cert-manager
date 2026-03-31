package factory

import (
	"context"

	"github.com/Anonymouscn/cert-manager/src/cert"
	certManagerError "github.com/Anonymouscn/cert-manager/src/error"
	tencentCommon "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	tencentProfile "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	tencentSSL "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/ssl/v20191205"
)

const (
	TencentSP = "Tencent"
)

// TencentServiceManager 腾讯服务管理器
type TencentServiceManager struct{}

func (manager *TencentServiceManager) ServiceProvider() string {
	return TencentSP
}

// TencentCertificateManager 腾讯证书管理器
type TencentCertificateManager struct {
	*tencentSSL.Client // 继承腾讯云 SSL 客户端 (云客户端) 二次封装
	*TencentServiceManager
}

// NewTencentCertificateManager 新建腾讯证书管理器
func NewTencentCertificateManager(
	secretID, secretKey, region string) (*TencentCertificateManager, error) {
	credential := tencentCommon.NewCredential(secretID, secretKey)
	tencentSSLClient, err := tencentSSL.NewClient(
		credential,
		region,
		tencentProfile.NewClientProfile(),
	)
	if err != nil {
		return nil, err
	}
	return &TencentCertificateManager{
		tencentSSLClient,
		&TencentServiceManager{},
	}, nil
}

func (manager *TencentCertificateManager) CertificateAuthority() []string {
	return []string{"TrustAsia", "SecureSite", "GeoTrust", "GlobalSign", "WoTrus", "DNSPod", "CFCA"}
}

func (manager *TencentCertificateManager) GetCertificateList(
	ctx context.Context, params *cert.GetCertificateListParams) (
	*cert.GetCertificateListResult, error) {
	_, err := manager.DescribeCertificatesWithContext(
		ctx,
		&tencentSSL.DescribeCertificatesRequest{},
	)
	if err != nil {
		return nil, err
	}
	return &cert.GetCertificateListResult{}, nil
}

// ApplyCertificate 申请证书
func (manager *TencentCertificateManager) ApplyCertificate(
	ctx context.Context, params *cert.ApplyCertificateParams) (
	*cert.ApplyCertificateResult, error) {
	projectID := uint64(0)
	resp, err := manager.ApplyCertificateWithContext(ctx, &tencentSSL.ApplyCertificateRequest{
		DvAuthMethod: params.AuthMethod,
		DomainName:   params.DomainName,
		ProjectId:    &projectID,
		Alias:        params.Alias,
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.Response == nil {
		return nil, &certManagerError.NoContentError{}
	}
	return &cert.ApplyCertificateResult{
		CertificateID: resp.Response.CertificateId,
	}, nil
}

// CancelAuditCertificate 取消证书审核
func (manager *TencentCertificateManager) CancelAuditCertificate(
	ctx context.Context, params *cert.CancelAuditCertificateParams) (bool, error) {
	resp, err := manager.CancelAuditCertificateWithContext(
		ctx,
		&tencentSSL.CancelAuditCertificateRequest{
			CertificateId: params.CertificateID,
		},
	)
	if err != nil {
		return false, err
	}
	if resp == nil || resp.Response == nil {
		return false, &certManagerError.NoContentError{}
	}
	return *resp.Response.Result, nil
}

// CheckCertificateDomainVerification 检查证书认证状态
func (manager *TencentCertificateManager) CheckCertificateDomainVerification(
	ctx context.Context, params *cert.CheckCertificateDomainVerificationParams) (
	*cert.CheckCertificateDomainVerificationResult, error) {
	resp, err := manager.CheckCertificateDomainVerificationWithContext(
		ctx,
		&tencentSSL.CheckCertificateDomainVerificationRequest{
			CertificateId: params.CertificateID,
		},
	)
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.Response == nil {
		return nil, &certManagerError.NoContentError{}
	}
	var list []*cert.DomainVerificationResult
	data := resp.Response.VerificationResults
	for _, item := range data {
		ok := *item.LocalCheck == 1 && *item.CaCheck == 2
		list = append(list, &cert.DomainVerificationResult{
			Domain:           item.Domain,
			VerifyType:       item.VerifyType,
			CheckPass:        &ok,
			CheckValue:       item.CheckValue,
			StateDescription: item.LocalCheckFailReason,
			Frequently:       item.Frequently,
			Issued:           item.Issued,
		})
	}
	return &cert.CheckCertificateDomainVerificationResult{
		VerificationResults: list,
	}, nil
}

// GetDownloadCertificateUrl 获取证书下载链接
func (manager *TencentCertificateManager) GetDownloadCertificateUrl(
	_ context.Context, params *cert.GetDownloadCertificateUrlParams) (
	*cert.GetDownloadCertificateUrlResult, error) {
	resp, err := manager.DescribeDownloadCertificateUrl(
		&tencentSSL.DescribeDownloadCertificateUrlRequest{
			CertificateId: params.CertificateID,
		},
	)
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.Response == nil {
		return nil, &certManagerError.NoContentError{}
	}
	return &cert.GetDownloadCertificateUrlResult{
		Filename: resp.Response.DownloadFilename,
		URL:      resp.Response.DownloadCertificateUrl,
	}, nil
}

// DeleteCertificate 删除证书
func (manager *TencentCertificateManager) DeleteCertificate(
	ctx context.Context, params *cert.DeleteCertificateParams) (bool, error) {
	resp, err := manager.DeleteCertificateWithContext(
		ctx, &tencentSSL.DeleteCertificateRequest{
			CertificateId: params.CertificateID,
		},
	)
	if err != nil {
		return false, err
	}
	if resp == nil || resp.Response == nil {
		return false, &certManagerError.NoContentError{}
	}
	return *resp.Response.DeleteResult, nil
}

// RevokeCertificate 吊销证书
func (manager *TencentCertificateManager) RevokeCertificate(
	ctx context.Context, params *cert.RevokeCertificateParams) (
	*cert.RevokeCertificateResult, error) {
	resp, err := manager.DeleteCertificateWithContext(
		ctx,
		&tencentSSL.DeleteCertificateRequest{
			CertificateId: params.CertificateID,
		},
	)
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.Response == nil {
		return nil, &certManagerError.NoContentError{}
	}
	return nil, err
}

// TencentDNSManager 腾讯 DNS 管理器
type TencentDNSManager struct {
	*TencentServiceManager
}
