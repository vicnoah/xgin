package xgin

// Config EGIN config
type Config struct {
	// gin扩展配置
	EnableCors                    bool     // 打开跨域，默认开启
	AccessControlAllowOrigin      []string // 允许访问域名,默认:localhost
	AccessControlAllowHeaders     []string // 允许的header头,默认:"Content-Type", "AccessToken", "X-CSRF-Token", "Authorization"
	AccessControlAllowCredentials bool     // 设置为true,允许ajax异步请求带cookie信息,默认true
	AccessControlAllowMethods     []string // 允许请求方法,默认:"GET", "POST", "PUT", "DELETE", "OPTIONS"
	AccessControlExposeHeaders    []string // 允许跨域访问的header,默认:"Content-Length"
}

// DefaultConfig ...
func DefaultConfig() *Config {
	return &Config{
		EnableCors:                    true,
		AccessControlAllowOrigin:      []string{"localhost"},
		AccessControlAllowHeaders:     []string{"Content-Type", "Authorization", "X-CSRF-Token"},
		AccessControlAllowCredentials: true,
		AccessControlAllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AccessControlExposeHeaders:    []string{"Content-Length"},
	}
}
