# Changelog

## v0.1.5
_发布日期：2027-01-01_

- test: `health_test.go` 连真实 Firebird 5 覆盖健康 / 连接管理器 Shutdown 后 / 零值三条路径。

## v0.1.4
_发布日期：2027-01-01_

- fix: 建表 SQL 改用 `BLOB SUB_TYPE TEXT`（Firebird 无内置 `TEXT` 类型，原 SQL 报
  `Invalid command - Specified domain or source column TEXT does not exist`）
- fix: 幂等建表改用 `EXECUTE BLOCK` 脚本（Firebird 5 不支持 `CREATE TABLE IF NOT EXISTS`，
  原 SQL 报 `Unexpected end of command` / `Token unknown ... IF`），依赖 go-sql-based-storage
  v0.1.4 的 `CreateTableScriptProvider` 可选接口
- fix: `NowTimestampSql` 的「未接入真实驱动验证」注释已按实测更新（DATEDIFF 秒数在 Firebird 5 上可用）
- test: 单元测试不再用 sqlite3 直接跑 Firebird 方言建表，改为注入 sqlite 专用 provider
- ci: workflow 改用 `go-version-file` 读取 go.mod 的 Go 版本，不再写死 1.23/1.25
- test: 真实 Firebird 5（sl-firebird:13050）跑通 34 项锁语义子测试（2 项 MultiLock 由能力位
  AtomicBatch 自然跳过），耗时 16.58s

## v0.1.3
_发布日期：2026-12-30_

- build: 依赖对齐到 go-storage v0.2.0 / go-storage-lock v0.3.8

## v0.0.2
_发布日期：2026-10-24_

- build: require published go-events v0.0.5

## v0.0.1
_发布日期：2026-10-12_

- build: 依赖改为已发布版本，移除本地 replace
