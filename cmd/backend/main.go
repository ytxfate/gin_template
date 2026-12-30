package main

import (
	"context"
	"fmt"
	"gin_template/internal/backend/middleware"
	"gin_template/internal/backend/routers"
	"gin_template/internal/backend/webconfig"
	"gin_template/internal/pkg/configs"
	"gin_template/internal/pkg/dbtools"
	"gin_template/pkg/logger"
	"gin_template/pkg/syscfg"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dnephin/pflag"
	"github.com/gin-gonic/gin"
)

var ( // 构建信息记录
	gitHash      string
	buildTime    string
	goVersion    string
	remoteOrigin string
)

// NOTE: 从命令行初始化部分参数 及 初始化部分默认配置数值
var addr = pflag.StringP("addr", "a", "0.0.0.0:8081", "服务监听地址[ip:port],缺失ip可能导致swagger文档异常")
var secretKey = pflag.StringP("secret", "s", "xxxxxxxx", "密钥")
var apiVersion = pflag.StringP("api_version", "n", "v1.0", "版本")
var apiPrefixPath = pflag.StringP("api_prefix", "p", "/api", "接口前缀")
var env = pflag.StringP("env", "e", "", "运行环境[生产环境判断优先]{ DEV/SIT/UAT/PRE_PROD/PROD }")
var buildInfo = pflag.BoolP("version", "v", false, "输出版本构建信息")
var nacosHost = pflag.StringP("nacos_host", "", "", "nacos host      (-e 指定有效部署环境下生效)")
var nacosPort = pflag.Int64P("nacos_port", "", 0, "nacos port      (-e 指定有效部署环境下生效)")
var nacosNamespace = pflag.StringP("nacos_namespace", "", "", "nacos namespace (-e 指定有效部署环境下生效)")
var nacosGroup = pflag.StringP("nacos_group", "", "", "nacos group     (-e 指定有效部署环境下生效)")
var nacosUsername = pflag.StringP("nacos_username", "", "", "nacos username  (-e 指定有效部署环境下生效)")
var nacosPassword = pflag.StringP("nacos_password", "", "", "nacos password  (-e 指定有效部署环境下生效)")

// @securitydefinitions.oauth2.password OAuth2Password
// @tokenUrl /api/v1.0/auth/login
// @scope {}
// @description OAuth protects our entity endpoints
func main() {
	pflag.Parse()
	if *buildInfo {
		fmt.Printf("Build TimeStamp   : %s\n", buildTime)
		fmt.Printf("GoLang Version    : %s\n", goVersion)
		fmt.Printf("Git Remote Origin : %s\n", remoteOrigin)
		fmt.Printf("Git Commit Hash   : %s\n", gitHash)
		return
	}

	syscfg.Init(
		syscfg.DeployEnv(*env),
		*nacosHost,
		*nacosPort,
		*nacosNamespace,
		*nacosGroup,
		*nacosUsername,
		*nacosPassword,
	)

	// 初始化 web 配置
	webconfig.InitConfig(webconfig.NewWeb(
		// NOTE: 从命令行初始化部分配置, 若不需要可以注释掉
		webconfig.WithAddr(*addr),
		webconfig.WithSecretKey(*secretKey),
		webconfig.WithVersion(*apiVersion),
		webconfig.WithApiPrefixPath(*apiPrefixPath),
	), syscfg.Cfg.Env)
	// 初始化日志服务
	logger.InitLogger(webconfig.Cfg.Env == syscfg.PROD)
	logger.Debugf("%s", webconfig.Cfg)
	// 初始化所有中间件配置
	err := configs.InitAllDBConfig(syscfg.Cfg.Env)
	if err != nil {
		panic(err)
	}
	// 参数校验中文翻译
	err = middleware.InitValidator("zh")
	if err != nil {
		logger.Fatal(err.Error())
	}

	// 数据库连接初始化
	err = dbtools.InitMongoDBTool()
	if err != nil {
		logger.Fatal(err.Error())
	}
	err = dbtools.InitGaussDBTool()
	if err != nil {
		logger.Fatal(err.Error())
	}

	if webconfig.Cfg.Env == syscfg.PROD {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := routers.Init()
	/* =============== 优雅关停 =============== */
	srv := &http.Server{
		Addr:    webconfig.Cfg.Web.Addr,
		Handler: engine,
	}
	go func() {
		err := srv.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			logger.Fatal(err.Error())
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	// 关闭数据库连接
	err = dbtools.CloseMongoDBTool()
	if err != nil {
		logger.Error(err.Error())
	}
	err = dbtools.CloseGaussDBTool()
	if err != nil {
		logger.Error(err.Error())
	}

	logger.Info("shutdown server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal(err.Error())
	}
	logger.Info("server exiting")
	/* ======================================= */
}
