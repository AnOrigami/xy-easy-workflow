package config

type System struct {
	Port       int    `mapstructure:"port" json:"port" yaml:"port"` // 端口值
	ApiBaseUrl string `mapstructure:"api-base-url" json:"api-base-url" yaml:"api-base-url"`
}
