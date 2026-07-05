# echo-template

一个干净的 `Echo + Fx` Go API 模板，内置可选的 Redis 基础能力。

当前仓库刻意只保留一套最小骨架，没有数据库、JWT、OAuth2 或复杂业务示例代码。默认只有一个演示模块 `test`，提供一个统一响应格式的演示接口：

- `GET /api/v1/test`
- 返回：

```json
{
  "code": 0,
  "data": "echo-template is running",
  "msg": "success"
}
```

详细使用说明见 [docs/TUTORIAL.md](docs/TUTORIAL.md)。

## 特性

- 基于 `github.com/labstack/echo/v5`
- 使用 `go.uber.org/fx` 做依赖装配
- 内置基础中间件：CORS、Request ID、请求日志、Recover、超时控制、统一错误响应
- 默认统一响应结构：`{code,data,msg}`
- `code` 使用业务码枚举，默认成功码为 `0`
- 内置 Swagger UI
- 内置可选 Redis 连接与缓存抽象
- 保留清晰的模块拆分方式，适合继续扩展
- 附带最基础的路由测试示例

## 项目结构

```text
.
├── cmd/app/                    # 启动入口
├── config/                     # 环境变量配置
├── docs/                       # Swagger 文档和使用教程
├── internal/
│   ├── app/                    # Fx 装配
│   ├── middleware/             # 全局中间件
│   ├── modules/
│   │   ├── modules.go          # 模块汇总
│   │   └── test/               # 业务最小示例模块，比如用户模块
│   └── router/                 # Echo 路由装配
├── pkg/
│   ├── cache/                  # 缓存接口与 Redis 实现
│   ├── errors/                 # API 错误结构
│   ├── httpserver/             # HTTP Server 封装
│   ├── logger/                 # 日志封装
│   ├── redis/                  # Redis 连接与生命周期管理
│   └── swaggerui/              # Swagger UI Handler
└── scripts/bootstrap-template.sh
```

## 快速开始

### 1. 初始化环境变量

```bash
make init-env
```

### 2. 本地启动

```bash
make run
```

如果你希望本地同时启用 Redis，先确保本机已有 Redis 服务，然后把 `.env` 里的：

```env
REDIS_ENABLED=true
REDIS_ADDR=localhost:6379
```

配好再启动。

### 3. 验证接口

```bash
curl http://localhost:8080/api/v1/test
```

预期返回：

```json
{
  "code": 0,
  "data": "echo-template is running",
  "msg": "success"
}
```

### 4. 查看 Swagger

启动后访问：

- `http://localhost:8080/swagger/index.html`

## Docker 运行

```bash
make init-env
make compose-up
```

`docker-compose.yml` 会同时启动：

- `app`
- `redis`

容器内应用会自动连接 `redis:6379`。

停止容器：

```bash
make compose-down
```

## 常用命令

```bash
make init-env
make deps
make run
make format
make test
make build
make swag-v1
make compose-up
make compose-down
make ls-deps
make upgrade-deps
```

## 模板使用方式

当前模块名已经是：

```text
echo-template
```

如果你基于这个模板创建新项目，可以执行：

```bash
./scripts/bootstrap-template.sh github.com/your-org/your-app your-app
```

它会做两件事：

1. 更新 `go.mod` 的 module 名
2. 替换项目里旧的模块引用

## 新增模块约定

建议每个模块按下面的方式组织：

```text
internal/modules/<name>/
├── <name>.module.go
├── <name>.router.go
└── <name>.controller.go
```

然后把模块注册到：

- `internal/modules/modules.go`

## Redis 使用约定

Redis 相关能力拆成两层：

- `pkg/redis`：管理连接、健康检查、关闭
- `pkg/cache`：对业务暴露更窄的缓存接口

建议业务模块依赖 `cache.Cache`，而不是直接在 controller 或 service 里操作底层 `*redis.Client`。

当前环境变量如下：

```env
REDIS_ENABLED=false
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0
REDIS_DIAL_TIMEOUT=3s
REDIS_READ_TIMEOUT=2s
REDIS_WRITE_TIMEOUT=2s
REDIS_HOST_PORT=6379
```

## 当前模板刻意不包含

- 用户系统
- OAuth2 登录
- JWT 鉴权
- MySQL
- 自动迁移
- CRUD 示例业务

这些能力建议按你的实际项目再加，模板本身保持干净。
