package config

type Server struct {
	System System `mapstructure:"system" json:"system" yaml:"system"`

	Mysql    Mysql `mapstructure:"mysql" json:"mysql" yaml:"mysql"`
	PgsqlCrm Pgsql `mapstructure:"pgsql-crm" json:"pgsql-crm" yaml:"pgsql-crm"`
	// http config
	HttpConf HttpConf `mapstructure:"httpConf" json:"httpConf" yaml:"httpConf"`
}
