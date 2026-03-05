package config

type HttpConf struct {
	MaxIdleCons        int `mapstructure:"max-idle-cons" yaml:"max-idle-cons" json:"maxIdleCons,default=10"`                          // 对所有host的最大链接数量(空闲)
	MaxIdleConsPerHost int `mapstructure:"max-idle-cons-per-host" yaml:"max-idle-cons-per-host" json:"maxIdleConsPerHost,default=10"` // 对每个host的最大链接数量(空闲)
	MaxConnsPerHost    int `mapstructure:"max-conns-per-host" yaml:"max-conns-per-host" json:"maxConnsPerHost,default=10"`            // 对每个host的最大链接数量
	IdleConnTimeout    int `mapstructure:"idle-conn-timeout" yaml:"idle-conn-timeout" json:"idleConnTimeout,default=10"`              // 最大空闲时间
	Timeout            int `mapstructure:"timeout" yaml:"timeout" json:"timeout,default=3"`                                           // 请求超时时间
	SlowThreshold      int `mapstructure:"slow-threshold" yaml:"slow-threshold" json:"slowThreshold,default=1000"`                    // 慢请求阈值
}
