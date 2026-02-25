package aliyun

import (
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	dysmsapi "github.com/alibabacloud-go/dysmsapi-20170525/v5/client"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/kordar/gosms"
)

type Provider struct {
	cfg    *gosms.SMSConfig
	client *dysmsapi.Client
}

func New(cfg *gosms.SMSConfig) (gosms.SMSProvider, error) {
	config := &openapi.Config{
		AccessKeyId:     tea.String(cfg.AccessKey),
		AccessKeySecret: tea.String(cfg.SecretKey),
	}

	endpoint := cfg.ExtraParams["endpoint"]
	if endpoint == "" {
		endpoint = "dysmsapi.aliyuncs.com"
	}
	config.Endpoint = tea.String(endpoint)

	client, err := dysmsapi.NewClient(config)
	if err != nil {
		return nil, err
	}

	return &Provider{
		cfg:    cfg,
		client: client,
	}, nil
}

func init() {
	gosms.RegisterProvider("aliyun", New)
}

func (p *Provider) HandleReport(body []byte) ([]gosms.SMSReport, error) {
	return nil, nil
}

func (p *Provider) HandleInbound(body []byte) ([]gosms.SMSInbound, error) {
	return nil, nil
}
