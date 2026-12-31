package firebird_storage

import (
	"context"
	"fmt"

	sql_based_storage "github.com/storage-lock/go-sql-based-storage"
)

// FirebirdSqlProvider Firebird 数据库的 SQL 方言提供者
// Firebird 不支持 MySQL 的 UNIX_TIMESTAMP(NOW())。
type FirebirdSqlProvider struct {
	*sql_based_storage.Sql92Provider
}

func NewFirebirdSqlProvider() *FirebirdSqlProvider {
	return &FirebirdSqlProvider{
		Sql92Provider: sql_based_storage.NewSql92Provider(),
	}
}

// NowTimestampSql Firebird 获取当前时间的 Unix 时间戳
// 修复：原来直接继承 Sql92Provider 的 "SELECT UNIX_TIMESTAMP(NOW())"，Firebird 不支持这两个
// MySQL 专有函数，执行即报语法错误，导致 GetTime 完全不可用。用 Firebird 的 DATEDIFF 函数
// 换算 1970-01-01 到 CURRENT_TIMESTAMP 的秒数差作为 Unix 时间戳。
// 已接入真实 Firebird 5 容器验证（sl-firebird:13050），返回值为 int64 秒数。
func (x *FirebirdSqlProvider) NowTimestampSql(ctx context.Context, tableFullName string) (string, []any) {
	return `SELECT DATEDIFF(SECOND, TIMESTAMP '1970-01-01 00:00:00', CURRENT_TIMESTAMP) FROM RDB$DATABASE`, nil
}

// CreateTableSql Firebird 的建表语句。
//
// 两处和 Sql92Provider 不同，都是真实 Firebird 5 上跑出来的：
//  1. Firebird 没有 `CREATE TABLE IF NOT EXISTS`，照抄 Sql92 会报
//     `Token unknown - line 1, column 23, IF`。幂等建表由
//     CreateTableIfNotExistsScript 用 EXECUTE BLOCK 实现，这里保留单条语句供方言自检
//     和建表语句文档使用。
//  2. 列类型 'TEXT' 在 Firebird 上不是内置类型，会报
//     `Invalid command - Specified domain or source column TEXT does not exist`，
//     大对象文本必须写成 `BLOB SUB_TYPE TEXT`（实际 64KB 以内的 JSON 走 BLOB 也正常回读）。
//
// 时间戳列不使用存储实现自己的 DDL 类型，保持 BIGINT（Firebird 原生支持）。
func (x *FirebirdSqlProvider) CreateTableSql(ctx context.Context, tableFullName string) (string, []any) {
	createTableSql := `CREATE TABLE %s (
    lock_id VARCHAR(255) NOT NULL PRIMARY KEY,
    owner_id VARCHAR(255) NOT NULL,
    version BIGINT NOT NULL,
    lock_information_json_string BLOB SUB_TYPE TEXT NOT NULL
)`
	return fmt.Sprintf(createTableSql, tableFullName), nil
}

// CreateTableIfNotExistsScript 用 Firebird 的 EXECUTE BLOCK 实现幂等建表。
// 差异：Sql92 的 `IF NOT EXISTS` 是 DDL 修饰，Firebird 不支持，只能用 PSQL 块里
// 查 RDB$RELATIONS 再 EXECUTE STATEMENT 动态建表。
// 已实测：连续执行两次不报错、RDB$RELATIONS 里只有一行，即幂等成立。
func (x *FirebirdSqlProvider) CreateTableIfNotExistsScript(ctx context.Context, tableFullName string) (string, []any, bool) {
	script := `EXECUTE BLOCK (tname VARCHAR(1024) = ?) AS BEGIN
  IF (NOT EXISTS(SELECT 1 FROM RDB$RELATIONS WHERE RDB$RELATION_NAME = UPPER(:tname))) THEN
    EXECUTE STATEMENT 'CREATE TABLE ' || :tname || ' (lock_id VARCHAR(255) NOT NULL PRIMARY KEY, owner_id VARCHAR(255) NOT NULL, version BIGINT NOT NULL, lock_information_json_string BLOB SUB_TYPE TEXT NOT NULL)';
END`
	return script, []any{tableFullName}, true
}

var _ sql_based_storage.CreateTableScriptProvider = (*FirebirdSqlProvider)(nil)
