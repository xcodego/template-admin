package main

import (
	"embed"
	_ "template-admin/docs"
	"template-admin/router"
	"template-admin/server"
	"template-admin/svc"

	"github.com/xcodego/shark/sharkapp"
)

// dist 由 build.sh 编译 client 产出，与 client 同级；go build 前须先有产物，否则 embed 失败。
//
//go:embed all:dist
var embeddedDist embed.FS

// @title template-admin
// @version 1.0

// @BasePath  /api

// @securityDefinitions.apiKey ApiKeyAuth
// @in header
// @name x-token

// go get -u github.com/swaggo/swag/cmd/swag
// go install github.com/swaggo/swag/cmd/swag@v1.16.4
// swag v1.16.4
//
// swag init --parseDependency -g  main.go

func main() {
	options, err := sharkapp.NewOption("kthird", "template-admin")
	if err != nil {
		panic(err)
	}
	app, err := sharkapp.New(options)
	if err != nil {
		panic(err)
	}
	svc := svc.NewContext(app)
	// Server 必须先于 Router：先挂鉴权分组并 initAuth，再注册业务路由。
	app.Hunt(server.NewServer(svc, embeddedDist), router.NewRouter(svc))
}
