package util

import (
	"github.com/vicnoah/elib/pkg/middleware"
)

// mdChain 链式中间件
var mdChain middleware.Middleware

// WithMiddleware 注入中间件
func WithMiddleware(mds ...middleware.Middleware) {
	mdChain = middleware.Chain(mds...)
}

// WrapChain 包装handler方法
//
// 如果需要中间件,需要在调用此方法前注入中间件
func WrapChain(handler middleware.Handler) middleware.Handler {
	return mdChain(handler)
}
