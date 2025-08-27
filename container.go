package xgin

import (
	"context"

	"github.com/gotomicro/ego/core/econf"
	"github.com/gotomicro/ego/core/elog"
	"github.com/gotomicro/ego/server/egin"
)

// Container ...
type Container struct {
	config             *Config
	name               string
	logger             *elog.Component
	ctx                context.Context
	configKey          string
	eginOptions        []egin.Option
	eginCorsOriginFunc func(origin string) bool // egin跨域处理函数
	eg                 *egin.Component
}

// DefaultContainer ...
func DefaultContainer() *Container {
	return &Container{
		config:      DefaultConfig(),
		ctx:         context.Background(),
		eginOptions: make([]egin.Option, 0),
		logger:      elog.DefaultLogger,
	}
}

// Load ...
func Load(key string) *Container {
	c := DefaultContainer()
	if err := econf.UnmarshalKey(key, &c.config); err != nil {
		c.logger.Panic("parse config error", elog.FieldErr(err), elog.FieldKey(key))
		return c
	}
	c.configKey = key

	c.logger = c.logger.With(elog.FieldComponentName(key))
	c.name = key
	return c
}

// Build 构建组件
// dopt 参数一为日志记录特殊options
func (c *Container) Build(options ...Option) *egin.Component {
	for _, option := range options {
		option(c)
	}

	// 初始化gin framework
	c.eg = egin.Load(c.configKey).Build(c.eginOptions...)
	// 跨域
	if c.config.EnableCors {
		withCorsIntercepter(c)
	}

	// 注入handler
	server := newComponent(c.eg)
	return server
}
