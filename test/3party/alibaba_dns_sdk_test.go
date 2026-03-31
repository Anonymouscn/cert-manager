package _party

import (
	"fmt"
	"testing"

	alidns "github.com/alibabacloud-go/alidns-20150109/v5/client"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
)

var aliDNSClient *alidns.Client

func init() {
	accessKeyId := ""
	accessKeySecret := ""
	aliDNSClient, err = alidns.NewClient(&openapiutil.Config{
		AccessKeyId:     &accessKeyId,
		AccessKeySecret: &accessKeySecret,
	})
	if err != nil {
		panic(err)
	}
}

func TestGetDNSRecord(t *testing.T) {
	resp, err := aliDNSClient.DescribeDomainRecords(&alidns.DescribeDomainRecordsRequest{
		DomainName: dara.String("anonymous.net.cn"),
		KeyWord:    dara.String("_dnsauth"),
		SearchMode: dara.String("EXACT"),
		Type:       dara.String("A"),
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(*resp.StatusCode, *resp.Body.TotalCount)
	fmt.Println(*resp.Body.DomainRecords.Record[0])
	//fmt.Println(*resp.Body.DomainRecords.Record[1])
}
