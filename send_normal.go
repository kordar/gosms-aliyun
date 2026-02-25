package aliyun

import (
	"fmt"

	"github.com/kordar/gosms"
)

func (p *Provider) SendSingle(req gosms.SMSRequest) ([]gosms.SMSResult, error) {
	// 阿里云只支持模板短信
	if req.TemplateID != "" {
		return p.SendTemplate(req)
	}
	return nil, fmt.Errorf("aliyun: SendSingle not supported without TemplateID")
}

func (p *Provider) SendMultiple(reqs []gosms.SMSRequest) ([]gosms.SMSResult, error) {
	// 阿里云 SendSms 接口支持一次发送给多个手机号（逗号分隔），但是必须是同一个模板和签名。
	// 如果 reqs 中包含不同的模板或签名，必须分批发送。
	// 这里简单起见，循环调用 SendSingle。
	var allResults []gosms.SMSResult

	for _, req := range reqs {
		results, err := p.SendSingle(req)
		if err != nil {
			return nil, err
		}
		allResults = append(allResults, results...)
	}

	return allResults, nil
}
