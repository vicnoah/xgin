package xgin

import (
	"time"

	"github.com/gin-contrib/cors"
)

// withCorsIntercepter 跨域注入
func withCorsIntercepter(c *Container) {
	corsConf := cors.Config{
		AllowOrigins:     c.config.AccessControlAllowOrigin,
		AllowMethods:     c.config.AccessControlAllowMethods,
		AllowHeaders:     c.config.AccessControlAllowHeaders,
		ExposeHeaders:    c.config.AccessControlExposeHeaders,
		AllowCredentials: c.config.AccessControlAllowCredentials,
		MaxAge:           12 * time.Hour,
	}
	if c.eginCorsOriginFunc != nil {
		corsConf.AllowOriginFunc = c.eginCorsOriginFunc
	}
	c.eg.Use(cors.New(corsConf))
}
