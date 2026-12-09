# echo-template

一个可直接开工的 `Echo + Fx` Go API 模板。默认只依赖环境变量就能启动；Redis 和 MySQL 都是可选能力。

## 现在有什么

- Echo HTTP 服务、Fx 装配、统一响应 `{code,data,msg}`
- 全局中间件：Request ID、CORS、访问日志、Recover、请求超时、统一错误处理
- 可选 Redis 与缓存接口 `cache.Cache`
- 可选 GORM，支持 `mysql` / `postgres` / `sqlite`
- 示例模块 `test`：缓存和 GORM 的最小用法
- 示例模块 `user`：用户与登录凭证的 CRUD，演示事务、软删除和业务错误
- `GET /health`、`GET /ready`
- Swagger UI
- Docker Compose：app + Redis + MySQL

业务码约定：

| code | 含义 |
| --- | --- |
| 0 | 成功 |
| 40000 | 参数错误 |
| 40003 | 密码不符合策略 |
| 40100 | 未认证 |
| 40300 | 无权限 |
| 40400 | 资源不存在 |
| 40900 | 资源冲突 |
| 50000 | 内部错误 |
| 50300 | 依赖未启用或不可用 |
| 50400 | 请求超时 |

## 项目结构

```text
.
├── cmd/app/                 # 启动入口
├── config/                  # 应用配置
├── docs/sql/                # MySQL 初始化脚本
├── internal/
│   ├── app/                 # Fx 装配与 HTTP 生命周期
│   ├── middleware/          # 统一错误处理
│   ├── modules/             # health、test、user
│   └── router/              # Echo 与 /api/v1
└── pkg/                     # cache、errors、gorm、logger、redis、response
```

## 快速开始

```bash
make init-env
make run
```

```bash
curl http://localhost:8080/health
curl http://localhost:8080/api/v1/test
```

Swagger：`http://localhost:8080/swagger/index.html`

默认 `DB_ENABLED=false`、`REDIS_ENABLED=false`。这时 `/ready` 仍返回成功，并把依赖标记为 `disabled`；用户接口会返回 `503 / 50300`。生产环境建议设置 `READY_REQUIRE_DEPENDENCIES=true`，让被关闭的依赖直接判定为未就绪，避免误配通过就绪检查。

本地打开 MySQL 时，在 `.env` 中设置：

```env
DB_ENABLED=true
DB_DRIVER=mysql
DB_DSN=app:app@tcp(127.0.0.1:3306)/app?charset=utf8mb4&parseTime=true&loc=Local
```

表结构见 `docs/sql/`。模板不在启动时自动迁移。

## Docker

```bash
make init-env
make compose-up
```

Compose 会覆盖容器内的 HTTP、Redis 和 MySQL 配置：应用固定监听 `8080`，并连接 compose 里的 `redis` 与 `mysql`。MySQL 首次初始化时执行 `docs/sql/*.sql`。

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
make test-race
make lint
make build
make swag-v1
make compose-up
make compose-down
```

## 模板改名

```bash
./scripts/bootstrap-template.sh github.com/your-org/your-app your-app
```

## 新增模块

```text
internal/modules/order/
├── order.module.go
├── order.router.go
├── order.controller.go
└── order.service.go
```

在 `internal/modules/modules.go` 注册。业务错误返回 `*errors.APIError`，不要在控制器里手写另一套 `{code,msg}`。

缓存依赖 `cache.Cache`。数据库依赖 `gorm.Client`，并先判断 `Enabled()`；不要在数据库关闭时把连接错误伪装成 500。

事务统一用 `repo.WithTx(ctx, func(ctx context.Context) error { ... })`：事务放在 `ctx` 里传递，仓储方法只接收 `ctx`，不要把 `*gorm.DB` 传进 service。并发写入触发唯一键冲突时，用 `gorm.IsDuplicateKey` 转成 `409 / 40900`。

## 用户模块接口

前缀均为 `/api/v1/user`：

- `GET /getUserInfo?id=`
- `GET /getUserList`
- `POST /createUser`
- `POST /updateUserInfo`
- `POST /updateUserStatus`
- `POST /resetUserPassword`
- `POST /deleteUser`

软删除后的用户名和登录账号可以再次使用。唯一约束建在生成列上，只约束未删除记录。密码使用 bcrypt，额外保存一份随机盐。

## 刻意不包含

- 登录、JWT、OAuth2
- 启动时自动迁移
- 消息队列和对象存储

这些等具体项目的边界确定后再加。
