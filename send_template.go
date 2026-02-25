package aliyun

import (
	"encoding/json"
	"fmt"
	"strings"

	dysmsapi "github.com/alibabacloud-go/dysmsapi-20170525/v5/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/kordar/gosms"
)

func (p *Provider) SendTemplate(req gosms.SMSRequest) ([]gosms.SMSResult, error) {
	if req.TemplateID == "" {
		return nil, fmt.Errorf("aliyun: missing TemplateCode")
	}

	if len(req.PhoneNumbers) == 0 {
		return nil, fmt.Errorf("aliyun: missing PhoneNumbers")
	}

	if len(req.PhoneNumbers) > 1000 {
		return nil, &gosms.SMSError{
			Code:     gosms.ErrTooManyMobiles,
			Provider: "aliyun",
			Message:  "phone numbers count exceeds limit 1000",
		}
	}

	sendSmsRequest := &dysmsapi.SendSmsRequest{
		PhoneNumbers: tea.String(strings.Join(req.PhoneNumbers, ",")),
		SignName:     tea.String(p.cfg.SignName),
		TemplateCode: tea.String(req.TemplateID),
	}

	// 处理模板参数
	params := make(map[string]string)
	if len(req.TemplateVars) > 0 {
		params = req.TemplateVars
	}

	if len(params) > 0 {
		paramBytes, err := json.Marshal(params)
		if err != nil {
			return nil, fmt.Errorf("aliyun: marshal params failed: %v", err)
		}
		sendSmsRequest.TemplateParam = tea.String(string(paramBytes))
	}

	// 使用 RuntimeOptions 可以配置超时等
	runtime := &util.RuntimeOptions{}

	resp, err := p.client.SendSmsWithOptions(sendSmsRequest, runtime)
	if err != nil {
		return nil, err
	}

	if resp.Body == nil {
		return nil, fmt.Errorf("aliyun: response body is nil")
	}

	success := tea.StringValue(resp.Body.Code) == "OK"

	var results []gosms.SMSResult
	for _, phone := range req.PhoneNumbers {
		results = append(results, gosms.SMSResult{
			PhoneNumber: phone,
			Success:     success,
			Code:        tea.StringValue(resp.Body.Code),
			Message:     tea.StringValue(resp.Body.Message),
			RequestID:   tea.StringValue(resp.Body.RequestId),
		})
	}

	if !success {
		return results, &gosms.SMSError{
			Code:     gosms.ErrUnknown,
			Provider: "aliyun",
			RawCode:  tea.StringValue(resp.Body.Code),
			Message:  tea.StringValue(resp.Body.Message),
		}
	}

	return results, nil
}
