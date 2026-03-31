package _party

import (
	//"os"

	"context"
	"fmt"

	tencentCommon "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	tencentProfile "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	_ "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/ssl"
	tencentSSL "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/ssl/v20191205"

	"testing"
)

var tencentSSLClient *tencentSSL.Client
var err error

func init() {
	credential := tencentCommon.NewCredential(
		//os.Getenv("TENCENTCLOUD_SECRET_ID"),
		//os.Getenv("TENCENTCLOUD_SECRET_KEY"),
		"",
		"",
	)
	tencentSSLClient, err = tencentSSL.NewClient(
		credential,
		"ap-guangzhou",
		tencentProfile.NewClientProfile(),
	)
	if err != nil {
		panic(err)
	}
}

func TestApplyCertificate(t *testing.T) {
	authMethod := "DNS"
	domainName := "cm-test.anonymous.net.cn"
	projectId := uint64(0)
	alias := "cm-test-1"
	resp, err := tencentSSLClient.ApplyCertificateWithContext(
		context.Background(),
		&tencentSSL.ApplyCertificateRequest{
			DvAuthMethod: &authMethod,
			DomainName:   &domainName,
			ProjectId:    &projectId,
			Alias:        &alias,
		},
	)
	if resp == nil || err != nil {
		t.Fatal(err)
	}
	fmt.Println(*resp.Response.CertificateId, *resp.Response.RequestId, err)
}

func TestGetCertificateList(t *testing.T) {
	limit := uint64(1000)
	resp, err := tencentSSLClient.DescribeCertificates(&tencentSSL.DescribeCertificatesRequest{
		Limit: &limit,
	})
	if resp == nil || err != nil {
		t.Fatal(err)
	}
	cnt := *resp.Response.TotalCount
	fmt.Println(cnt, *resp.Response.RequestId, err)
	for _, cert := range resp.Response.Certificates {
		fmt.Println(*cert.CertificateId, *cert.Domain, *cert.Alias, *cert.Status, *cert.InsertTime, *cert.IsExpiring)
	}
}

func TestGetCertificateDetails(t *testing.T) {
	certificateId := "VFR4pLGH"
	resp, err := tencentSSLClient.DescribeCertificateDetailWithContext(
		context.Background(),
		&tencentSSL.DescribeCertificateDetailRequest{
			CertificateId: &certificateId,
		},
	)
	if resp == nil || err != nil {
		t.Fatal(err)
	}
	fmt.Println(
		*resp.Response.CertificateId,
		*resp.Response.CertificateType,
		//*resp.Response.StatusMsg,
		*resp.Response.StatusName,
		*resp.Response.VerifyType,
		*resp.Response.InsertTime,
		*resp.Response.OrderId,

		*resp.Response.CertEndTime,

		//*resp.Response.DvAuthDetail.DvAuthKey,
		//*resp.Response.DvAuthDetail.DvAuthValue,
		//*resp.Response.DvAuthDetail.DvAuthDomain,

		//*resp.Response.DvAuthDetail.DvAuthPath,

		//*resp.Response.DvAuthDetail.DvAuthKeySubDomain,
		err,
	)
	DvRevokeAuthDetail := resp.Response.DvRevokeAuthDetail
	for _, dv := range DvRevokeAuthDetail {
		fmt.Println(
			*dv.DvAuthKey,
			*dv.DvAuthValue,
			*dv.DvAuthDomain,
			*dv.DvAuthPath,
			*dv.DvAuthSubDomain,
			*dv.DvAuthVerifyType)
	}
}

func TestCheckCertificateDomainVerification(t *testing.T) {
	certificateId := "VFR4pLGH"
	resp, err := tencentSSLClient.CheckCertificateDomainVerification(&tencentSSL.CheckCertificateDomainVerificationRequest{
		CertificateId: &certificateId,
	})
	if resp == nil || err != nil {
		t.Fatal(err)
	}
	for _, result := range resp.Response.VerificationResults {
		fmt.Println(
			*result.Domain,
			*result.VerifyType,
			*result.LocalCheck,
			*result.CaCheck,
			*result.LocalCheckFailReason,
			*result.Frequently,
			*result.Issued,
		)
	}
}

func TestGetDownloadCertificateUrl(t *testing.T) {
	certificateId := "VFR4pLGH"
	resp, err := tencentSSLClient.DescribeDownloadCertificateUrl(&tencentSSL.DescribeDownloadCertificateUrlRequest{
		CertificateId: &certificateId,
	})
	if resp == nil || err != nil {
		t.Fatal(err)
	}
	fmt.Println(*resp.Response.DownloadFilename, *resp.Response.DownloadCertificateUrl)
}

func TestCancelAuditCertificate(t *testing.T) {
	certificateId := "VFQQSpK1"
	resp, err := tencentSSLClient.CancelAuditCertificateWithContext(
		context.Background(),
		&tencentSSL.CancelAuditCertificateRequest{
			CertificateId: &certificateId,
		},
	)
	if resp == nil || err != nil {
		t.Fatal(err)
	}
	fmt.Println(*resp.Response.Result)
}

func TestDeleteCertificate(t *testing.T) {
	certificateId := "VFQaxLnO"
	resp, err := tencentSSLClient.DeleteCertificateWithContext(
		context.Background(),
		&tencentSSL.DeleteCertificateRequest{
			CertificateId: &certificateId,
		},
	)
	if resp == nil || err != nil {
		t.Fatal(err)
	}
	fmt.Println(*resp.Response.DeleteResult, *resp.Response.RequestId, err)
}
