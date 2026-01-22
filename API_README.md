# API 配置说明

## 配置文件

编辑项目根目录下的 `api_config.json` 文件来配置真实 API：

```json
{
  "apiEndpoint": "https://api.apimart.ai/v1/images/generations",
  "apiKey": "your-api-key-here",
  "model": "gemini-3-pro-image-preview",
  "timeout": 60
}
```

## 配置项说明

- **apiEndpoint**: API 接口地址 (默认为 `https://api.apimart.ai/v1/images/generations`)
- **apiKey**: 您的 API 密钥（Bearer Token，无需加 "Bearer " 前缀，程序会自动添加）
- **model**: 使用的模型名称，例如 `gemini-3-pro-image-preview`
- **timeout**: 请求超时时间（秒）

## 请求参数映射

前端参数会自动映射为 API 要求的格式：

- **分辨率**:
  - `1024` -> `1K`
  - `2048` -> `2K`
  - `4096` -> `4K`
- **尺寸**:
  - `1:1` -> `1:1` (保持不变)

## 故障排除

如果 API 调用失败：

1. 检查 `api_config.json` 中的 `apiKey` 是否已填写。
2. 确认网络连接正常。
3. 查看应用控制台或弹窗中的错误信息。
