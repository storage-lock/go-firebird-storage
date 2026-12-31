package firebird_storage

import (
	"context"
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/storage-lock/go-sql-based-storage"
	"github.com/storage-lock/go-storage"
	"github.com/stretchr/testify/assert"
)

type testSqlite3ConnectionManager struct {
	db *sql.DB
}

func (t *testSqlite3ConnectionManager) Name() string {
	return "test-sqlite3"
}

func (t *testSqlite3ConnectionManager) Take(ctx context.Context) (*sql.DB, error) {
	return t.db, nil
}

func (t *testSqlite3ConnectionManager) Return(ctx context.Context, db *sql.DB) error {
	return nil
}

func (t *testSqlite3ConnectionManager) Shutdown(ctx context.Context) error {
	return nil
}

// sqliteTestProvider 仅供本仓单元测试使用：测试连接管理器背后是 sqlite3 内存库，
// 而真实 Firebird 方言的幂等建表是 EXECUTE BLOCK 脚本，sqlite 不认。这里包一层，
// 把建表交回 sqlite3 支持的 `CREATE TABLE IF NOT EXISTS`，其余 SQL 仍走 Sql92。
type sqliteTestProvider struct {
	*sql_based_storage.Sql92Provider
}

func (sqliteTestProvider) CreateTableIfNotExistsScript(context.Context, string) (string, []any, bool) {
	return "CREATE TABLE IF NOT EXISTS storage_lock (lock_id VARCHAR(255) NOT NULL PRIMARY KEY, owner_id VARCHAR(255) NOT NULL, version BIGINT NOT NULL, lock_information_json_string TEXT NOT NULL)", nil, true
}

var _ sql_based_storage.CreateTableScriptProvider = sqliteTestProvider{}

// newSQLiteTestStorage 用 sqlite3 内存库构造一个 FirebirdStorage，单元测试不连真库。
func newSQLiteTestStorage(t *testing.T) *FirebirdStorage {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:test.db?mode=memory")
	assert.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	opts := sql_based_storage.NewSqlBasedStorageOptions().
		SetConnectionManager(&testSqlite3ConnectionManager{db: db}).
		SetSqlProvider(sqliteTestProvider{Sql92Provider: sql_based_storage.NewSql92Provider()})
	s, err := NewFirebirdStorage(context.Background(), opts)
	assert.NoError(t, err)
	assert.NotNil(t, s)
	return s
}

func TestNewFirebirdStorage_Valid(t *testing.T) {
	s := newSQLiteTestStorage(t)
	assert.Equal(t, StorageName, s.GetName())
}

func TestFirebirdStorage_GetName(t *testing.T) {
	assert.Equal(t, StorageName, newSQLiteTestStorage(t).GetName())
}

func TestFirebirdStorage_Capabilities(t *testing.T) {
	caps := newSQLiteTestStorage(t).Capabilities()
	assert.Contains(t, caps, storage.CapabilityCAS)
	assert.Contains(t, caps, storage.CapabilityReliableTime)
}

func TestFirebirdStorage_Init(t *testing.T) {
	s := newSQLiteTestStorage(t)
	assert.NoError(t, s.Init(context.Background()))
}

func TestFirebirdStorage_Close(t *testing.T) {
	assert.NoError(t, newSQLiteTestStorage(t).Close(context.Background()))
}

// 真实 Firebird 的建表方言：必须是 BLOB SUB_TYPE TEXT（Firebird 没有 TEXT 类型），
// 且不得使用 Firebird 不支持的 CREATE TABLE IF NOT EXISTS。
func TestFirebirdSqlProvider_CreateTableSql(t *testing.T) {
	sqlText, _ := NewFirebirdSqlProvider().CreateTableSql(context.Background(), "storage_lock")
	assert.Contains(t, sqlText, "CREATE TABLE storage_lock")
	assert.Contains(t, sqlText, "BLOB SUB_TYPE TEXT")
	assert.NotContains(t, sqlText, "IF NOT EXISTS")
	assert.NotContains(t, sqlText, "lock_information_json_string TEXT")
}

// 幂等建表脚本：EXECUTE BLOCK + RDB$RELATIONS 存在性判断，并带有表名参数。
func TestFirebirdSqlProvider_CreateTableIfNotExistsScript(t *testing.T) {
	script, params, ok := NewFirebirdSqlProvider().CreateTableIfNotExistsScript(context.Background(), "storage_lock")
	assert.True(t, ok)
	assert.Equal(t, []any{"storage_lock"}, params)
	assert.Contains(t, script, "EXECUTE BLOCK")
	assert.Contains(t, script, "RDB$RELATIONS")
	assert.Contains(t, script, "BLOB SUB_TYPE TEXT")
}
