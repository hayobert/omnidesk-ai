package infra

import (
	"context"

	commonconfig "github.com/hayobert/omnidesk-ai/internal/common/config"
	storagesvc "github.com/hayobert/omnidesk-ai/internal/common/storage"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// Infra holds process-level dependencies injected into request context.
type Infra struct {
	DB      *gorm.DB
	Redis   *redis.Client
	Storage *storagesvc.Storage
	Config  commonconfig.Config
}

type key struct{}

// With stores infra in context.
func With(ctx context.Context, in Infra) context.Context {
	return context.WithValue(ctx, key{}, in)
}

// From reads infra from context.
func From(ctx context.Context) Infra {
	v, _ := ctx.Value(key{}).(Infra)
	return v
}
