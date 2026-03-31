package cert

// GetCertificateListParams 获取证书列表参数
type GetCertificateListParams struct {
}

// GetCertificateListResult 获取证书列表结果
type GetCertificateListResult struct{}

// ApplyCertificateParams 申请证书参数
type ApplyCertificateParams struct {
	// 证书 ID (服务商/机构提供，此字段仅用于重新申请证书，可以自动吊销旧证书)
	CertificateID *string `json:"certificate_id,omitempty" name:"CertificateID"`

	// 认证方式
	AuthMethod *string `json:"auth_method,omitempty" name:"AuthMethod"`

	// 申请域名
	DomainName *string `json:"domain_name,omitempty" name:"DomainName"`

	// 证书别名
	Alias *string `json:"alias,omitempty" name:"Alias"`

	// 证书关联邮箱
	Email *string `json:"email,omitempty" name:"Email"`

	// 证书关联手机
	Phone *string `json:"phone,omitempty" name:"Phone"`

	// 证书有效期 (月, 0为默认值，由三方服务或机构决定)
	ValidityPeriod *int `json:"validity_period,omitempty" name:"ValidityPeriod"`

	// 加密算法 [ECC/RSA]
	EncryptAlgorithm *string `json:"encrypt_algorithm,omitempty" name:"EncryptAlgorithm"`

	// 第三方其他信息
	ThirdPartyExtra *map[string]any `json:"third_party_extra,omitempty" name:"ThirdPartyExtra"`
}

// ApplyCertificateResult 申请证书结果
type ApplyCertificateResult struct {
	// 新证书 ID (服务商/机构提供)
	CertificateID *string `json:"certificate_id,omitempty" name:"CertificateID"`

	// 第三方其他信息
	ThirdPartyExtra *map[string]any `json:"third_party_extra,omitempty" name:"ThirdPartyExtra"`
}

// CancelAuditCertificateParams 取消证书审核参数
type CancelAuditCertificateParams struct {
	CertificateID *string `json:"certificate_id,omitempty" name:"CertificateID"`
}

// CheckCertificateDomainVerificationParams 检查证书认证状态参数
type CheckCertificateDomainVerificationParams struct {
	// 证书 ID
	CertificateID *string `json:"certificate_id,omitempty" name:"CertificateID"`
}

// DomainVerificationResult 单个域名认证结果
type DomainVerificationResult struct {
	// 证书绑定的域名
	Domain *string `json:"domain,omitempty" name:"Domain"`

	// 域名验证类型 [DNS / FILE / DNS_AUTO / DNS_PROXY / FILE_PROXY]
	VerifyType *string `json:"verify_type,omitempty" name:"VerifyType"`

	// 是否检测通过 [false 未通过, true 通过]
	CheckPass *bool `json:"check_pass,omitempty" name:"CheckPass"`

	// 检查到的值。
	CheckValue []*string `json:"check_value,omitnil,omitempty" name:"CheckValue"`

	// 状态描述
	StateDescription *string `json:"state_description,omitempty" name:"StateDescription"`

	// 是否被限频拦截 [false 未被限频, true 被限频]
	Frequently *bool `json:"Frequently,omitnil,omitempty" name:"Frequently"`

	// 证书是否已经签发 [false 未签发, true 已签发]
	Issued *bool `json:"Issued,omitnil,omitempty" name:"Issued"`
}

// CheckCertificateDomainVerificationResult 检查证书认证状态结果
type CheckCertificateDomainVerificationResult struct {
	VerificationResults []*DomainVerificationResult `json:"verification_results,omitnil,omitempty" name:"VerificationResults"`
}

// GetDownloadCertificateUrlParams 获取证书下载链接参数
type GetDownloadCertificateUrlParams struct {
	CertificateID *string `json:"certificate_id,omitempty" name:"CertificateID"`
}

// GetDownloadCertificateUrlResult 获取证书下载链接结果
type GetDownloadCertificateUrlResult struct {
	// 证书压缩包文件名
	Filename *string `json:"filename,omitempty" name:"Filename"`

	// 证书下载链接
	URL *string `json:"url,omitempty" name:"URL"`
}

// DeleteCertificateParams 删除证书参数
type DeleteCertificateParams struct {
	CertificateID *string `json:"certificate_id,omitempty" name:"CertificateID"`
}

// RevokeCertificateParams 吊销证书参数
type RevokeCertificateParams struct {
	CertificateID *string `json:"certificate_id,omitempty" name:"CertificateID"`
}

// RevokeCertificateResult 吊销证书结果
type RevokeCertificateResult struct {
}
