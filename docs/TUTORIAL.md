# echo-template 使用教程

## 1. 模板里有什么

- Echo HTTP 服务和 Fx 装配
- 统一响应 `{code,data,msg}`，业务码见 `pkg/response/code.go`
- 可选 Redis：`pkg/redis` 管连接，`pkg/cache` 给业务用
- 可选 GORM：`pkg/gorm`，驱动由 `DB_DRIVER` 决定
- `test` 模块演示缓存和数据库降级
- `user` 模块演示真实的分层、事务和软删除
- `/health` 只表示进程活着，`/ready` 会检查已启用的数据库和 Redis；`READY_REQUIRE_DEPENDENCIES=true` 时依赖被关闭会判定为未就绪

接口示例：

```bash
curl http://localhost:8080/api/v1/test
```

```json
{"code":0,"data":"echo-template is running","msg":"success"}
```

## 2. 初始化

直接使用当前模块名时，不需要改 `go.mod`。

改成自己的项目时：

```bash
./scripts/bootstrap-template.sh github.com/acme/todo-api todo-api
make init-env
```

`.env.example` 是配置清单。`make init-env` 只在 `.env` 不存在时复制它。

数据库默认关闭。要连本地 MySQL：

```env
DB_ENABLED=true
DB_DRIVER=mysql
DB_DSN=app:app@tcp(127.0.0.1:3306)/app?charset=utf8mb4&parseTime=true&loc=Local
```

先执行 `docs/sql/user.sql` 和 `docs/sql/items.sql`。`DB_ENABLED=true` 但 `DB_DSN` 为空时，进程会在启动阶段失败。

## 3. 运行和验证

```bash
make run
```

- 存活：`http://localhost:8080/health`
- 就绪：`http://localhost:8080/ready`
- 示例：`http://localhost:8080/api/v1/test`
- 文档：`http://localhost:8080/swagger/index.html`

Docker：

```bash
make init-env
make compose-up
```

容器内端口固定为 `8080`。宿主机端口仍由 `.env` 的 `HTTP_PORT` 决定。Compose 会启动 Redis 和 MySQL，并把应用连过去。

## 4. 先看哪些文件

1. `cmd/app/main.go`
2. `config/config.go`
3. `internal/app/app.go`
4. `internal/router/router.go`
5. `internal/modules/modules.go`
6. `internal/modules/test/`
7. `internal/modules/user/`
8. `pkg/errors/`、`pkg/response/`
9. `pkg/redis/`、`pkg/cache/`、`pkg/gorm/`

## 5. 新增一个模块

保持和 `user` 一样的拆分：控制器只做绑定和响应，服务层做校验和业务错误，仓储层做数据库。

模块注册到 `internal/modules/modules.go`。路由挂到注入的 `/api/v1` 分组。

错误处理只有一条路径：

```go
if err != nil {
    return err
}
```

参数错误、冲突和未找到返回 `pkg/errors` 里的 `APIError`。不要再调用 `response.Error` 自己拼一套状态码，否则业务码会和错误中间件分叉。`WrapAPIError` 会复制哨兵错误，可以安全地包上 `ErrBadRequest`。

数据库关闭时，仓储返回 `ErrDatabaseDisabled`，调用方会得到 HTTP 503 和业务码 50300。

## 6. 缓存和数据库

业务代码依赖 `cache.Cache`。Redis 关闭时这个实现会返回 `ErrCacheUnavailable`，读取方按未命中处理即可。

`test.ListItems` 把完整 JSON 写入缓存。不要缓存一个占位字符串再在命中时返回空列表。

GORM 查询使用 `client.Native()`。连接串不会写进日志。软删除用户的唯一约束在 `docs/sql/user.sql` 的生成列上，模型标签不再声明会把已删除行也算进去的唯一索引。

## 7. Swagger 和测试

改完接口注释后：

```bash
make swag-v1
make test
```

`user` 仓储测试使用 sqlite，覆盖分页总数和 `LIKE` 转义。`pkg/errors` 覆盖哨兵错误不被修改。

## 8. 什么时候再加鉴权和迁移

登录、JWT 和自动迁移都还没放进模板。等项目确定账号体系和发布流程后再加，避免模板里同时存在两套半成品方案。
