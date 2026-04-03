package main

import (
	"fmt"
	"game/middleware"
	"game/platform"
	"game/pull"
	route "game/router"
	"game/summary"
	"game/utils"
	"log"
	"os"
	"path/filepath"

	"github.com/valyala/fasthttp"
	_ "go.uber.org/automaxprocs"
)

type taskFn func(args ...string)

var taskCb = map[string]taskFn{
	"cq9_logout_all": platform.CQ9LogoutAll,
}

func WEBInit() {

	app := route.SetupRouter()
	srv := &fasthttp.Server{
		Handler:            middleware.Use(app.Handler),
		ReadTimeout:        route.ApiTimeout,
		WriteTimeout:       route.ApiTimeout,
		Name:               "game",
		MaxRequestBodySize: 51 * 1024 * 1024,
	}
	fmt.Printf("game %s running %s\r\n", os.Args[3], utils.GamePort)
	if err := srv.ListenAndServe(utils.GamePort); err != nil {
		log.Fatalf("Error in ListenAndServe: %s", err)
	}
}

func main() {

	argc := len(os.Args)
	if argc < 4 {
		fmt.Printf("%s <etcds> <cfgPath>  <http|callback|pull>\r\n", os.Args[0])
		return
	}

	b := utils.BuildInfo{
		Program:        filepath.Base(os.Args[0]),
		GitReversion:   gitReversion,
		BuildTime:      buildTime,
		BuildGoVersion: buildGoVersion,
	}

	fmt.Printf("gitReversion = %s\r\nbuildGoVersion = %s\r\nbuildTime = %s\r\n", gitReversion, buildGoVersion, buildTime)

	switch os.Args[3] {
	case "http":
		utils.Parse(b, os.Args[1], ETCDName, ETCDPass, os.Args[2], os.Args[3])
		WEBInit()
	case "callback":
		utils.Parse(b, os.Args[1], ETCDName, ETCDPass, os.Args[2], os.Args[3])
		Venue()
	case "pull":
		//场馆拉单
		utils.Parse(b, os.Args[1], ETCDName, ETCDPass, os.Args[2], os.Args[3])
		plat, ok := pull.Pull[os.Args[4]]
		if ok {
			fmt.Println(plat.PullOrder(os.Args[5:]))
		}
	case "pull-job":
		//场馆拉单
		utils.Parse(b, os.Args[1], ETCDName, ETCDPass, os.Args[2], os.Args[3])
		pull.OrderPullServ(os.Args[4:]...)
	case "summary":
		//场馆汇总
		utils.Parse(b, os.Args[1], ETCDName, ETCDPass, os.Args[2], os.Args[3])
		plat, ok := summary.Dispatch[os.Args[4]]
		if ok {
			fmt.Println(plat.Execute(os.Args[5:]))
		}
		return
	case "report":
		//定时任务 - 使用Asynq分布式调度
		utils.Parse(b, os.Args[1], ETCDName, ETCDPass, os.Args[2], os.Args[3])
		summary.RunCronReport()
		return
	case "task": //一次性执行脚本入口

		if len(os.Args) < 5 {
			fmt.Println("task args error")
			return
		}

		//定时任务 - 使用Asynq分布式调度
		utils.Parse(b, os.Args[1], ETCDName, ETCDPass, os.Args[2], os.Args[3])
		taskTy := os.Args[4]
		if fn, ok := taskCb[taskTy]; ok {
			fn(os.Args[5:]...)
			fmt.Printf("task:%s exec succeed\n", taskTy)
			return
		}

		fmt.Printf("task:%s unsupported\n", taskTy)
		return
	default:
		return
	}

}
