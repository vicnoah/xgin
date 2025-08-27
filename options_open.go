package xgin

import (
	"github.com/gotomicro/ego/server/egin"
)

// 外部可用自定义配置

// WithEGinOptions 处理egin options
func WithEGinOptions(options ...egin.Option) Option {
	return func(c *Container) {
		c.eginOptions = options
	}
}

// WithGinCorsOriginFunc 处理egin跨域函数
func WithGinCorsOriginFunc(f func(origin string) bool) Option {
	return func(c *Container) {
		c.eginCorsOriginFunc = f
	}
}
