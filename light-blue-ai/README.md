# light-blue-ai

一个最小可运行的 Spring AI 对话服务示例，暴露了 REST 接口供外部调用。

## 技术栈

- Spring Boot 3.5.0
- Spring AI 1.1.3
- OpenAI Chat Model Starter

## 启动前准备

1. 安装 JDK 17+
2. 设置 OpenAI Key：

```bash
export OPENAI_API_KEY=你的密钥
```

## 启动

```bash
mvn spring-boot:run
```

## 调用接口

```bash
curl -X POST 'http://localhost:8080/api/chat' \
  -H 'Content-Type: application/json' \
  -d '{"message":"你好，简单介绍一下你自己"}'
```

返回示例：

```json
{
  "reply": "你好，我是 Light Blue AI 的简洁中文助手。"
}
```
