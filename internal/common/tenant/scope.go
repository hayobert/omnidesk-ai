package tenant

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Scope 是一次请求/任务所需的租户作用域：RLS 事务、租户 ID 与可选用户 ID。
// 参考 go-zero 的做法，由 Middleware 写入 context，logic / repo 通过 FromContext
// 读取，不再把 tx / tenantID 当作参数在各层之间手工传递。
type Scope struct {
	DB       *gorm.DB
	TenantID uuid.UUID
	UserID   uuid.UUID
	HasUser  bool
}

type scopeKey struct{}

// WithScope 把租户作用域写入 context。worker / 公共入口在没有 HTTP 中间件时
// 也用它构造同样的请求上下文。
func WithScope(ctx context.Context, scope Scope) context.Context {
	return context.WithValue(ctx, scopeKey{}, scope)
}

// FromContext 读取 context 中的租户作用域。
func FromContext(ctx context.Context) (Scope, bool) {
	scope, ok := ctx.Value(scopeKey{}).(Scope)
	return scope, ok
}

// DBFrom 是 FromContext(...).DB 的便捷写法，缺失时返回 nil。
func DBFrom(ctx context.Context) *gorm.DB {
	scope, _ := FromContext(ctx)
	return scope.DB
}

// IDFrom 是 FromContext(...).TenantID 的便捷写法，缺失时返回 uuid.Nil。
func IDFrom(ctx context.Context) uuid.UUID {
	scope, _ := FromContext(ctx)
	return scope.TenantID
}

// UserIDFrom 是 FromContext(...).UserID 的便捷写法，缺失时返回 uuid.Nil。
func UserIDFrom(ctx context.Context) uuid.UUID {
	scope, _ := FromContext(ctx)
	return scope.UserID
}
