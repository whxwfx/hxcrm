package main

import (
	"os"
	"strings"

	"github.com/whxwfx/hxgoai-scaffold/config"
	"github.com/whxwfx/hxgoai-scaffold/internal/app"
)

// @title           HXCRM API
// @version         1.0
// @description     HXCRM 业务与运维接口
// @BasePath        /
// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
// @description 输入 Bearer 及 IAM 为 CRM 签发的应用访问令牌，以空格分隔。浏览器使用同源应用 Cookie，写入另需 X-CRM-Request: 1。
func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	configPath := "../../config/data"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		configPath = args[0]
	}

	cfg, err := config.New(configPath)
	if err != nil {
		app.LogStartupError(err)
		return 1
	}

	rt := app.NewRuntime(cfg)
	go rt.StartHTTPServer()
	if err := rt.WaitForShutdown(); err != nil {
		return 1
	}
	return 0
}
