# vbasedata v2 基础组件库

`vbasedata/v2`（`github.com/aveyuan/vbasedata/v2`）是面向 Go 服务的基础设施组件封装库。v2 按能力拆分为独立子包，调用方可按需引入，避免拉入无关的数据库/邮件/验证码等重依赖。

> 如需 v1 平铺单包版本，请使用 tag `v0.0.15`。

## 子包列表

- `github.com/aveyuan/vbasedata/v2/config`：通用配置结构体（`App`、`Http`、`Grpc`），零外部依赖。
- `github.com/aveyuan/vbasedata/v2/gormx`：MySQL、PostgreSQL、SQLite 的 GORM 客户端（`gormx.New`）；支持自动建库、连接探测超时、连接池空闲回收（`Maxidletime`）、表前缀（`TablePrefix`）及 SQLite 自动 WAL / 内存库单连接保护。
- `github.com/aveyuan/vbasedata/v2/redisx`：Redis 单机、集群和哨兵客户端（`redisx.New`）；支持 ACL `Username`、`DialTimeout` 与 `TLS`。
- `github.com/aveyuan/vbasedata/v2/cache`：统一短期缓存接口定义（`cache.Cache`），零外部依赖。
- `github.com/aveyuan/vbasedata/v2/cache/lru`：基于 `golang-lru/v2/expirable` 的内存 LRU 短期缓存实现（`lru.New`），不引入 Redis 依赖。
- `github.com/aveyuan/vbasedata/v2/cache/redis`：基于 `go-redis/v9` 的 Redis 短期缓存实现（`redis.New`），使用 Lua 实现原子消费与自增，兼容 Redis < 6.2，支持前缀/超时/日志选项，不引入 LRU 依赖。
- `github.com/aveyuan/vbasedata/v2/captcha`：数学验证码（`captcha.New`）；`Generate` 只返回 ID 与图片数据，`Verify` 校验并消费。
- `github.com/aveyuan/vbasedata/v2/email`：SMTP 邮件发送（`email.New`），支持 `SendMsgContext`、发送超时、`From`（兼容旧字段 `Form`）以及多收件人/抄送/密送。
- `github.com/aveyuan/vbasedata/v2/pond`：基于 `github.com/alitto/pond/v2` 的任务池封装（`pond.New`），支持 `Submit`、`SubmitErr`、panic 捕获日志与带超时 `Stop`。
- `github.com/aveyuan/vbasedata/v2/idgen`：雪花 ID 生成器（`idgen.New` / `idgen.NewWithConfig`），支持自动扩位与自定义位宽配置。

## 示例

连接型客户端必须关闭：

```go
db, closeDB, err := gormx.New(cfg, logger)
if err != nil {
	return err
}
defer closeDB()
_ = db
```

## 测试

默认测试只运行本地单元测试，不会读取 `.env` 或连接外部服务：

```bash
go test ./...
go test -race ./...
go vet ./...
```

MySQL、PostgreSQL、Redis 和 SMTP 测试是显式启用的集成测试。仅在隔离环境中设置凭据，并执行：

```bash
VB_RUN_INTEGRATION=1 go test ./...
```

集成测试启用后才会从仓库根目录加载本地 `.env`；该文件已被 Git 忽略，不能提交真实凭据。
