# echo-template 使用教程

这份文档面向“把模板拿来就开始开发”的场景来写。

## 1. 这个模板现在有什么

当前模板只保留了最基础的后端骨架：

- Echo HTTP 服务
- Fx 依赖装配
- 一组全局中间件
- Swagger UI
- 一个最小模块 `test`
- 一个测试接口 `GET /api/v1/test`
- 统一响应结构 `{code,data,msg}`

接口返回：

```json
{
  "code": 0,
  "data": "echo-template is running",
  "msg": "success"
}
```

这样做的目的很简单：让你接手后能从一个干净的起点继续长，而不是先拆一堆别人预置的业务代码。

## 2. 初始化项目

### 2.1 如果你直接使用当前仓库名

什么都不用改，直接往下走。

### 2.2 如果你要把它变成你的新项目

执行：

```bash
./scripts/bootstrap-template.sh github.com/acme/todo-api todo-api
```

这个脚本会：

1. 修改 `go.mod` 的 module 名
2. 替换仓库中的旧模块引用

## 3. 初始化环境变量

```bash
make init-env
```

它会在根目录生成 `.env`。

默认配置已经足够跑起来，核心配置如下：

```env
APP_NAME=echo-template
APP_VERSION=1.0.0
APP_ENV=development

HTTP_PORT=8080
HTTP_ALLOW_ORIGINS=http://localhost:3000,http://localhost:8080

LOG_DIR=/tmp/logs
LOG_LEVEL=debug

SWAGGER_ENABLED=true
```

## 4. 本地运行

```bash
make run
```

启动后访问：

- API: `http://localhost:8080/api/v1/test`
- Swagger UI: `http://localhost:8080/swagger/index.html`

## 5. 验证接口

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

## 6. 使用 Docker 运行

```bash
make init-env
make compose-up
```

停止：

```bash
make compose-down
```

这个最小模板的 `docker-compose.yml` 只启动应用本身，不再附带 MySQL、Redis 之类的依赖。

## 7. 先看哪些文件

建议按这个顺序读：

1. `cmd/app/main.go`
2. `config/config.go`
3. `internal/app/app.go`
4. `internal/router/router.go`
5. `internal/router/api/router.go`
6. `internal/modules/modules.go`
7. `internal/modules/test/`

## 8. 模块怎么加

建议保持和当前模板一致的拆分：

```text
internal/modules/order/
├── order.module.go
├── order.router.go
└── order.controller.go
```

### 8.1 `order.controller.go`

负责 HTTP 输入输出：

- 读取参数
- 调用服务
- 返回响应

### 8.2 `order.router.go`

负责路由注册：

- 路由路径
- HTTP 方法
- 绑定控制器方法

### 8.3 `order.module.go`

负责给 Fx 注册构造函数和路由注入：

```go
var Module = fx.Module(
	"order",
	fx.Provide(
		NewController,
	),
	fx.Invoke(RegisterRoutes),
)
```

### 8.4 在模块汇总里接入

把模块加到：

- `internal/modules/modules.go`

## 9. Swagger 怎么更新

接口注释写好后执行：

```bash
make swag-v1
```

会更新：

- `docs/docs.go`
- `docs/swagger.json`
- `docs/swagger.yaml`

## 10. 测试怎么写

模板里已经保留了一个最基础的路由测试示例，你可以照着这个方式为新模块补测试。

运行测试：

```bash
make test
```

## 11. 常用命令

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
```

## 12. 什么时候再把数据库、鉴权加回来

建议在下面这些时机再逐步接入：

- 需求已经明确需要持久化数据
- 已经有真正的登录模型和权限边界
- 已经确定缓存或异步能力是项目必须项

在那之前，保持模板干净，开发体验通常会更好。
