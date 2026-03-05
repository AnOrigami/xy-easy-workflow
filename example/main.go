package main

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"

	. "github.com/AnOrigami/xy-easy-workflow/example/event"
	"github.com/AnOrigami/xy-easy-workflow/example/schedule"
	core "github.com/AnOrigami/xy-easy-workflow/workflow"
	"github.com/AnOrigami/xy-easy-workflow/workflow/config"
	. "github.com/AnOrigami/xy-easy-workflow/workflow/engine"
	. "github.com/AnOrigami/xy-easy-workflow/workflow/web_api"
)

func DBConnConfig(connectStr string, logLevel int) {
	DBConnConfigurator.DBConnectString = connectStr
	DBConnConfigurator.LogLevel = 3 // 日志级别(默认3) 1:Silent 2:Error 3:Warn 4:Info
	if logLevel > 0 {
		DBConnConfigurator.LogLevel = logLevel
	}
}

func main() {
	var cfg config.Server
	core.Viper(&cfg)
	DBConnConfig(cfg.Mysql.Dsn(), cfg.Mysql.LogLevel)
	// ----------------------------开启流程引擎----------------------------
	StartWorkFlow(&cfg, false, &MyEvent{})

	// ----------------------------生成一个示例流程----------------------------
	// CreateExampleProcess()

	// 开启工作流计划任务:每10秒钟执行一次自动完成任务(免审)
	start, _ := time.ParseInLocation("2006-01-02 15:04:05", "2023-10-27 00:00:00", time.Local)
	end, _ := time.ParseInLocation("2006-01-02 15:04:05", "2199-10-27 00:00:00", time.Local)
	go ScheduleTask("自动完成任务", start, end, 10, schedule.AutoFinishTask)

	// ----------------------------开启web api----------------------------
	// 这里需要注意：如果你的业务系统也同时使用了swagger
	// 你希望业务系统的swagger页面(以下简称“业务swagger”)与easy-workflow内置web api的swagger（以下简称“工作流swagger”）同时开启
	// 必须做到：
	// 1、业务swagger与工作流swagger必须使用同一个访问路由，即假如业务swagger访问路由是"/swagger/*any",则工作流swagger必须也是这个路由
	// 2、由于同一个端口下不能起两个同名的路由地址，所以业务系统web api与easy-workflow内置web api必须使用不同的端口
	// 我做过多种尝试，希望在同一个端口下，业务系统swagger使用路由“/X ”,工作流swagger使用路由"/Y"，但x、y只能存活一个，必然有一个不能访问
	// swagger-ui.css、swagger-ui-bundle.js、swagger-ui-standalone-preset.js这几个文件，猜测其原因，虽然module是两个，swag库是全局的
	// 在此情况下，css文件等只能适配一个路由地址。以上是我的尝试与猜测，有知道的同学可以联系我告知正确的打开方式

	// 本项目采用gin运行web api，首先生成一个gin.Engine
	engine := gin.New()
	// 这里定义中间件
	engine.Use(gin.Logger())   // gin的默认log，默认输出是os.Stdout，即屏幕
	engine.Use(gin.Recovery()) // 从任何panic中恢复，并在出现panic时返回http 500
	StartWebApi(engine, cfg.System.ApiBaseUrl, true, "/swagger/*any", fmt.Sprintf(":%d", cfg.System.Port))
}
