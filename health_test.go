package firebird_storage

import (
	"context"
	"os"
	"testing"

	_ "github.com/nakagami/firebirdsql" // 注册 database/sql 的 "firebirdsql" 驱动
	sql_based_storage "github.com/storage-lock/go-sql-based-storage"
	"github.com/storage-lock/go-storage"
	"github.com/stretchr/testify/assert"
)

// TestFirebirdStorageHealth 连真实 Firebird 验证 HealthCheckable（Health 由嵌入的
// *SqlBasedStorage 提供，本仓不重复实现）。连得上返回 nil，连接池 Shutdown 之后
// 必须报错，零值方言不得 SIGSEGV。
func TestFirebirdStorageHealth(t *testing.T) {
	dsn := os.Getenv("STORAGE_LOCK_FIREBIRD_DSN")
	if dsn == "" {
		dsn = "firebird://sysdba:masterkey@127.0.0.1:13050/var/lib/firebird/data/storage_lock.fdb"
	}
	ctx := context.Background()
	cm := storage.NewDsnConnectionManager("firebirdsql", dsn)
	s, err := NewFirebirdStorage(ctx, sql_based_storage.NewSqlBasedStorageOptions().
		SetConnectionManager(cm).
		SetTableFullName("health_probe"))
	if err != nil {
		t.Skipf("Firebird 不可用，跳过：%v", err)
	}
	var health storage.HealthCheckable = s
	assert.Nil(t, health.Health(ctx))

	// 连接池被 Shutdown 之后必须翻成不健康。
	assert.Nil(t, cm.Shutdown(ctx))
	assert.NotNil(t, health.Health(ctx))

	// 零值方言的嵌入指针是 nil，Health 不得 SIGSEGV（go-sql-based-storage v0.1.6 修）。
	var zero FirebirdStorage
	assert.NotNil(t, zero.Health(ctx))
}
