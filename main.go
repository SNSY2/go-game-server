package main

import (
	"log"

	"game-server/internal/server"
)

func main() {
	s := server.New(":8080") //创建服务对象（初始化 mux，注册路由）
	//log.Fatal()如果启动失败（端口占用、权限问题），立刻把错误打印出来并退出
	log.Fatal(s.Run()) //s.Run()真正开始监听端口、对外提供 HTTP 服务

}
