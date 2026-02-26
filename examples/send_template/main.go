package main

import (
	"fmt"
	"os"

	"github.com/kordar/gosms"
	_ "github.com/kordar/gosms-aliyun" // Register aliyun provider
)

func main() {
	// 请替换为实际的 AccessKeyId 和 AccessKeySecret
	accessKey := os.Getenv("ALIYUN_ACCESS_KEY")
	secretKey := os.Getenv("ALIYUN_SECRET_KEY")

	signName := ""     // 替换为您的签名
	templateCode := "" // 替换为您的模板CODE

	if accessKey == "" || secretKey == "" {
		fmt.Println("Please set ALIYUN_ACCESS_KEY and ALIYUN_SECRET_KEY env vars")
		return
	}

	cfg := gosms.NewSMSConfig("aliyun", accessKey, secretKey).
		WithSign(signName)

	provider, err := gosms.NewSMSProvider(cfg)
	if err != nil {
		panic(err)
	}

	// 准备模板参数
	templateVars := map[string]string{
		"plate": "粤B12345",
	}

	req := gosms.NewSMSRequest([]string{""}, ""). // 替换为接收手机号
							WithTemplateID(templateCode).
							WithTemplateVars(templateVars)

	results, err := provider.SendTemplate(*req)
	if err != nil {
		fmt.Printf("Send failed: %v\n", err)
		return
	}

	for _, res := range results {
		fmt.Printf("Send result: %+v\n", res)
	}
}
