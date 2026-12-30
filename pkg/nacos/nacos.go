package nacos

import (
	"errors"
	"fmt"
	"gin_template/pkg/logger"
	"gin_template/pkg/syscfg"
	"net/http"
	"sync"
	"time"

	"resty.dev/v3"
)

var restyCli = resty.New().
	SetTimeout(time.Second * 5)

type cli struct{}

var (
	NacosCli *cli
	onceInit sync.Once
)

type loginRes struct {
	AccessToken string `json:"accessToken"`
	// TokenTtl    int64  `json:"tokenTtl"`
	// GlobalAdmin bool   `json:"globalAdmin"`
	// Username    string `json:"username"`
}

// nacos 认证获取 token
func (c *cli) Login() (token string, err error) {
	// curl -X POST 'http://127.0.0.1:8848/nacos/v3/auth/user/login' -d 'username=xxx&password=xxx'
	var resp *resty.Response
	resp, err = restyCli.R().
		SetRetryCount(3).
		SetRetryWaitTime(time.Second).
		SetRetryAllowNonIdempotent(true).
		SetRetryConditions(
			func(r *resty.Response, err error) bool { // return true to retry
				return r.StatusCode() != http.StatusOK
			},
		).
		SetQueryParams(map[string]string{
			"username": syscfg.Cfg.Nacos.Username,
			"password": syscfg.Cfg.Nacos.Password,
		}).
		SetResult(&loginRes{}).
		Post(fmt.Sprintf(
			"http://%s:%d/nacos/v3/auth/user/login",
			syscfg.Cfg.Nacos.Host,
			syscfg.Cfg.Nacos.Port,
		))
	if resp != nil {
		logger.Debugf(
			"nacos login: %s %s (status code: %d)",
			resp.Request.Method,
			resp.Request.URL,
			resp.StatusCode(),
		)
	}
	if err != nil {
		return
	}

	if code := resp.StatusCode(); code != http.StatusOK {
		err = fmt.Errorf("request fail, StatusCode: %d", code)
		return
	}
	logRes := resp.Result().(*loginRes)
	if logRes == nil || logRes.AccessToken == "" {
		err = errors.New("request success, but no token return")
		return
	}
	token = logRes.AccessToken
	return
}

type cfgContent struct {
	Content string `json:"content"` //	配置内容
	// EncryptedDataKey string `json:"encryptedDataKey"` //	配置的加解密密钥，仅在使用配置加解密插件时有此值
	ContentType string `json:"contentType"` //	配置的类型，如TEXT,JSON等
	// Md5              string `json:"md5"`              //	配置的md5值
	// LastModified     int64  `json:"lastModified"`     //	配置的最后修改时间
	// Beta             bool   `json:"beta"`             //	配置是否有灰度配置
}

type confResp struct {
	// Code    int32      `json:"code"`
	// Message string     `json:"message"`
	Data cfgContent `json:"data"`
}

// 获取 Nacos 配置
func (c *cli) GetConfig(accessToken, dataId string) (config string, configType string, err error) {
	var resp *resty.Response
	resp, err = restyCli.R().
		SetRetryCount(3).
		SetRetryWaitTime(time.Second).
		SetRetryAllowNonIdempotent(true).
		SetRetryConditions(
			func(r *resty.Response, err error) bool { // return true to retry
				return r.StatusCode() != http.StatusOK
			},
		).
		SetQueryParams(map[string]string{
			"accessToken": accessToken,
			"namespaceId": syscfg.Cfg.Nacos.Namespace,
			"groupName":   syscfg.Cfg.Nacos.Group,
			"dataId":      dataId,
		}).
		SetResult(&confResp{}).
		Get(fmt.Sprintf(
			"http://%s:%d/nacos/v3/client/cs/config",
			syscfg.Cfg.Nacos.Host,
			syscfg.Cfg.Nacos.Port,
		))
	if resp != nil {
		logger.Infof(
			"nacos cs config: %s %s (status code: %d)",
			resp.Request.Method,
			resp.Request.URL,
			resp.StatusCode(),
		)
	}
	if err != nil {
		return
	}

	if code := resp.StatusCode(); code != http.StatusOK {
		err = fmt.Errorf("request fail, StatusCode: %d", code)
		return
	}
	cr := resp.Result().(*confResp)

	if cr == nil || cr.Data.Content == "" {
		err = errors.New("request success, but no config return")
		return
	}
	config = cr.Data.Content
	configType = cr.Data.ContentType
	return
}
