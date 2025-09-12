package main

import (
	"bookstore/config"
	"bookstore/global"
	"bookstore/web/router"
	"fmt"
	"net/http"
)

func main() {
	config.InitConfig("conf/config.yaml")
	fmt.Println(config.APPConfig)
	global.InitMysql()
	global.InitRedis()

	r := router.InitRoute()

	addr := fmt.Sprintf("localhost:%d", config.APPConfig.Server.Port)

	server := &http.Server{
		Addr:    addr,
		Handler: r,
	}
	err := server.ListenAndServe()
	if err != nil {
		fmt.Println(err)
		fmt.Println("服务器启动失败")
		return
	}
}
