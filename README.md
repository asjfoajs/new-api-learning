# New API Learning

这是一个从 `new-api` 项目中提取的学习项目，专注于两个核心接口的实现：

## 接口说明

基于 Gin 框架实现的两个 OpenAI 兼容接口：

1. `POST /v1/completions` - 文本补全接口
2. `POST /v1/chat/completions` - 聊天补全接口

## 快速开始

### 1. 安装依赖

```bash
go mod download
```

### 2. 运行项目

```bash
go run main.go
```

或者指定端口：

```bash
PORT=8080 go run main.go
```

### 3. 测试接口

```bash
# 测试 /v1/chat/completions
curl -X POST http://localhost:3000/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your-token-here" \
  -d '{
    "model": "gpt-3.5-turbo",
    "messages": [
      {"role": "user", "content": "Hello!"}
    ]
  }'

# 测试 /v1/completions
curl -X POST http://localhost:3000/v1/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your-token-here" \
  -d '{
    "model": "text-davinci-003",
    "prompt": "Say hello",
    "max_tokens": 50
  }'
```

## 项目结构

```
new-api-learning/
├── main.go              # 主程序入口
├── router/              # 路由定义
│   └── relay-router.go  # 包含两个接口的路由配置
├── controller/          # 控制器
│   └── relay.go        # Relay 控制器实现
├── middleware/         # 中间件
│   ├── auth.go         # Token 认证中间件
│   ├── distributor.go  # 渠道分发中间件
│   ├── model-rate-limit.go # 模型请求限流中间件
│   ├── cors.go         # CORS 中间件
│   ├── stats.go        # 统计中间件
│   ├── request-id.go   # 请求 ID 中间件
│   ├── logger.go       # 日志中间件
│   └── utils.go        # 工具函数
├── types/              # 类型定义
│   └── relay_format.go # Relay 格式类型
├── common/             # 通用工具包
├── constant/           # 常量定义
├── dto/                # 数据传输对象
├── model/              # 数据模型
├── service/            # 业务逻辑服务
├── relay/              # Relay 相关实现
├── setting/            # 配置相关
└── logger/              # 日志相关
```

## 接口路径

- `POST /v1/completions` - 文本补全
- `POST /v1/chat/completions` - 聊天补全

## 中间件说明

这两个接口使用了以下中间件（按顺序）：

1. **CORS** - 跨域资源共享
2. **StatsMiddleware** - 统计中间件
3. **TokenAuth** - Token 认证
4. **ModelRequestRateLimit** - 模型请求限流
5. **Distribute** - 渠道分发

## 环境变量

可以通过环境变量或 `.env` 文件配置：

- `PORT` - 服务端口（默认：3000）
- `GIN_MODE` - Gin 运行模式（debug/release，默认：release）
- `SESSION_SECRET` - Session 密钥（可选）
- `DEBUG` - 是否启用调试模式（true/false）

## 注意事项

- 本项目仅包含这两个接口相关的代码和依赖
- 所有导入路径已从 `github.com/QuantumNous/new-api` 更新为 `github.com/QuantumNous/new-api-learning`
- 需要根据实际需求配置数据库、Redis 等依赖服务
- 这是一个学习项目，用于理解 API 网关的核心实现

## 开发说明

项目已经包含了完整的依赖链，可以直接运行。如果遇到编译错误，请确保：

1. Go 版本 >= 1.18
2. 所有依赖已正确安装：`go mod download`
3. 环境变量配置正确
# new-api-demo
