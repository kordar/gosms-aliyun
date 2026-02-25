# Aliyun SMS Provider for gosms

此模块实现了 [gosms](https://github.com/kordar/gosms) 的阿里云短信服务 (Aliyun Dysmsapi) 适配器。

## 安装

```bash
go get github.com/kordar/gosms-aliyun
```

## 配置

在使用前，请确保您已在阿里云控制台获取了 `AccessKeyId`、`AccessKeySecret`、`签名` 和 `模板CODE`。

### 初始化配置

```go
import (
    "github.com/kordar/gosms"
    _ "github.com/kordar/gosms-aliyun" // 注册 aliyun provider
)

func main() {
    // 基础配置
    cfg := gosms.NewSMSConfig("aliyun", "您的AccessKeyId", "您的AccessKeySecret").
        WithSign("您的短信签名")
    
    // 可选配置
    // cfg.WithExtraParam("endpoint", "dysmsapi.aliyuncs.com") // 默认 endpoints
    // cfg.WithExtraParam("region", "cn-hangzhou")             // 默认 region

    provider, err := gosms.NewSMSProvider(cfg)
    if err != nil {
        panic(err)
    }
}
```

## 使用示例

### 发送模板短信

阿里云短信服务主要基于模板发送。

```go
// 准备请求
// PhoneNumbers: 接收手机号列表
// Content: 留空，阿里云不使用普通文本内容
req := gosms.NewSMSRequest([]string{"13800138000", "13800138001"}, "").
    WithTemplate("SMS_123456789"). // 模板CODE
    WithTemplateVars(map[string]string{
        "code": "1234", // 模板变量
    })

// 发送
results, err := provider.SendTemplate(*req)
if err != nil {
    // 处理发送错误
    panic(err)
}

// 处理结果
for _, res := range results {
    if res.Success {
        fmt.Printf("手机号 %s 发送成功, RequestID: %s\n", res.PhoneNumber, res.RequestID)
    } else {
        fmt.Printf("手机号 %s 发送失败, 错误码: %s, 错误信息: %s\n", res.PhoneNumber, res.Code, res.Message)
    }
}
```

## 支持的方法

| 方法 | 说明 | 备注 |
| --- | --- | --- |
| `SendTemplate` | 发送模板短信 | **推荐**。支持单次发送给多个手机号（相同模板和签名）。 |
| `SendSingle` | 发送单条短信 | 内部调用 `SendTemplate`，必须提供 TemplateID。 |
| `SendMultiple` | 批量发送短信 | 内部循环调用 `SendTemplate`。 |

## 注意事项

1.  **模板变量**：请确保 `WithTemplateVars` 中的 key 与您在阿里云控制台申请的模板变量一致。
2.  **批量发送**：阿里云 `SendSms` 接口支持一次请求发送给多个手机号（上限通常为 1000 个），但要求使用相同的签名和模板。本 SDK 的 `SendTemplate` 方法已支持此特性。
