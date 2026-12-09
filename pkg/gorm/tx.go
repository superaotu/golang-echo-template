package gorm

import (
	"context"

	"gorm.io/gorm"
)

type txKey struct{}

// WithTx 在事务中执行 fn，并把事务放进 ctx 传递给下游仓储方法。
func WithTx(ctx context.Context, db *gorm.DB, fn func(context.Context) error) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

// FromContext 取出 ctx 中的事务，取不到时回落到 fallback。
func FromContext(ctx context.Context, fallback *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok && tx != nil {
		return tx.WithContext(ctx)
	}
	return fallback.WithContext(ctx)
}
