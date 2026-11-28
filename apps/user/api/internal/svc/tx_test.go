package svc

import (
	"context"
	"testing"

	"api/internal/query"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func dryDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(mysql.New(mysql.Config{
		DSN:                       "root:p@tcp(127.0.0.1:3306)/app?charset=utf8mb4&parseTime=True&loc=Local",
		SkipInitializeWithVersion: true,
	}), &gorm.Config{DryRun: true, DisableAutomaticPing: true, SkipDefaultTransaction: true})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return db
}

// 已带事务的 ctx 上再调 Transaction 必须直接复用，不会开新事务。
// 这里故意把 s.db 留成 nil：一旦走到 xgorm.Tx 分支就会 nil 解引用 panic。
func TestTransactionReusesOuterTx(t *testing.T) {
	s := &ServiceContext{} // db == nil
	ctx := withTx(context.Background(), dryDB(t))

	called := false
	if err := s.Transaction(ctx, func(ctx context.Context) error {
		called = true
		if _, ok := txFrom(ctx); !ok {
			t.Fatal("回调 ctx 应携带外层事务")
		}
		return nil
	}); err != nil {
		t.Fatalf("Transaction: %v", err)
	}
	if !called {
		t.Fatal("回调未执行")
	}
}

// DAO(ctx) 在事务 ctx 上取到的仓储可用，且沿用事务连接。
func TestDAOOnTxCtx(t *testing.T) {
	ctx := withTx(context.Background(), dryDB(t))
	s := &ServiceContext{query: query.Use(dryDB(t))}

	if _, err := s.DAO(ctx).User().FindById(1); err != nil {
		t.Fatalf("FindById: %v", err)
	}
}
