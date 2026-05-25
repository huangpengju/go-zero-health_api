// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	Version string `json:",default=1.0.0,env=APP_VERSION"`
	DB      DBConf `json:",optional"`
}

type DBConf struct {
	// DataSource 为空时跳过 DB 就绪检查；示例: user:pass@tcp(127.0.0.1:3306)/dbname?parseTime=true
	DataSource string `json:",optional,env=DB_DATA_SOURCE"`
}
