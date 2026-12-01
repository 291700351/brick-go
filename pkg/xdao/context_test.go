package xdao

import (
	"context"
	"testing"

	"gorm.io/gorm"
)

func TestDefaultAndTxContext(t *testing.T) {
	SetDefault(nil)
	t.Cleanup(func() { SetDefault(nil) })

	if Default() != nil {
		t.Fatalf("Default 应为 nil")
	}

	// 事务优先：ctx 里有 tx 就用 tx，不看默认连接池
	tx := &gorm.DB{}
	ctx := WithTx(context.Background(), tx)
	if got, ok := TxFrom(ctx); !ok || got != tx {
		t.Fatalf("TxFrom 没取到事务")
	}
	if DB(ctx) != tx {
		t.Fatalf("DB(ctx) 应优先返回事务")
	}

	// 没事务时回落到默认连接池
	pool := &gorm.DB{}
	SetDefault(pool)
	if DB(context.Background()) != pool {
		t.Fatalf("DB(ctx) 应回落到默认连接池")
	}
	if DBFrom(context.Background(), tx) != tx {
		t.Fatalf("DBFrom 应返回 fallback")
	}
}

func TestRunTx_ReuseOuterTx(t *testing.T) {
	tx := &gorm.DB{}
	ctx := WithTx(context.Background(), tx)

	called := false
	err := RunTx(ctx, func(inner context.Context) error {
		called = true
		if got, ok := TxFrom(inner); !ok || got != tx {
			t.Fatalf("外层已有事务，RunTx 不应新开，且 ctx 里应保留原事务")
		}
		return nil
	})
	if err != nil || !called {
		t.Fatalf("RunTx 复用路径失败: err=%v called=%v", err, called)
	}
}

func TestRunTx_NoDB(t *testing.T) {
	SetDefault(nil)
	if err := RunTx(context.Background(), func(context.Context) error { return nil }); err == nil {
		t.Fatal("没有连接池时应该报错，而不是 panic")
	}
}
