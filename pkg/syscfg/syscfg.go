package syscfg

import (
	"encoding/base64"
	"encoding/json"
	"gin_template/pkg/hostlookup"
	"time"
)

type DeployEnv string

const (
	DEV      DeployEnv = "DEV"      // 开发环境
	SIT      DeployEnv = "SIT"      // SIT
	UAT      DeployEnv = "UAT"      // UAT
	PRE_PROD DeployEnv = "PRE_PROD" // 准生产
	PROD     DeployEnv = "PROD"     // 生产
)

type NacosServerConfig struct {
	Host      string
	Port      int64
	Namespace string
	Group     string
	Username  string `json:"-"`
	Password  string `json:"-"`
}

type Config struct {
	Env   DeployEnv
	Nacos *NacosServerConfig
}

func (c Config) String() string {
	cb, _ := json.Marshal(c)
	return string(cb)
}

var Cfg *Config

var DeployEnvNacosHostMapping = []Config{
	{
		Env: PROD,
		Nacos: &NacosServerConfig{
			Host:      "nacos-server-standalone",
			Port:      8848,
			Namespace: "public",
			Group:     "DEFAULT_GROUP",
			Username:  base64Decoder("bmFjb3M="),
			Password:  base64Decoder("bmFjb3M="),
		},
	},
	{
		Env: PRE_PROD,
		Nacos: &NacosServerConfig{
			Host:      "nacos-server-standalone-pre_prod",
			Port:      8848,
			Namespace: "public",
			Group:     "DEFAULT_GROUP",
			Username:  base64Decoder("bmFjb3M="),
			Password:  base64Decoder("bmFjb3M="),
		},
	},
	{
		Env: UAT,
		Nacos: &NacosServerConfig{
			Host:      "nacos-server-standalone-uat",
			Port:      8848,
			Namespace: "public",
			Group:     "DEFAULT_GROUP",
			Username:  base64Decoder("bmFjb3M="),
			Password:  base64Decoder("bmFjb3M="),
		},
	},
	{
		Env: SIT,
		Nacos: &NacosServerConfig{
			Host:      "nacos-server-standalone-sit",
			Port:      8848,
			Namespace: "public",
			Group:     "DEFAULT_GROUP",
			Username:  base64Decoder("bmFjb3M="),
			Password:  base64Decoder("bmFjb3M="),
		},
	},
	{
		Env: DEV,
		Nacos: &NacosServerConfig{
			Host:      "nacos-server-standalone-dev",
			Port:      8848,
			Namespace: "public",
			Group:     "DEFAULT_GROUP",
			Username:  base64Decoder("bmFjb3M="),
			Password:  base64Decoder("bmFjb3M="),
		},
	},
}

func base64Decoder(s string) string {
	res, _ := base64.StdEncoding.DecodeString(s)
	return string(res)
}

func Init(
	e DeployEnv,
	nacosHost string,
	nacosPort int64,
	nacosNamespace string,
	nacosGroup string,
	nacosUsername string,
	nacosPassword string,
) {
	if e != "" {
		for _, eh := range DeployEnvNacosHostMapping {
			if eh.Env == e {
				Cfg = &eh
				if nacosHost != "" {
					Cfg.Nacos.Host = nacosHost
				}
				if nacosPort > 0 {
					Cfg.Nacos.Port = nacosPort
				}
				if nacosNamespace != "" {
					Cfg.Nacos.Namespace = nacosNamespace
				}
				if nacosGroup != "" {
					Cfg.Nacos.Group = nacosGroup
				}
				if nacosUsername != "" {
					Cfg.Nacos.Username = nacosUsername
				}
				if nacosPassword != "" {
					Cfg.Nacos.Password = nacosPassword
				}
				return
			}
		}
	}

	for _, eh := range DeployEnvNacosHostMapping {
		Cfg = &eh // 如果没有匹配的则取最后一个
		if hostlookup.HostLookup(eh.Nacos.Host, time.Millisecond*1000) {
			break
		}
	}
}
