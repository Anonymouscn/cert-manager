package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Anonymouscn/cert-manager/src/api/bootstrap"
	"github.com/Anonymouscn/cert-manager/src/db"
)

// TODO 暂时直接启动 web 服务开发，后续通过命令行打包
func main() {
	ctx, cancel := context.WithCancel(context.Background())
	if err := bootstrap.Init(); err != nil {
		panic(fmt.Sprintf("http server start failed: %v", err))
	}
	db.Start()
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
		<-c
		cancel()
	}()
	<-ctx.Done()
}
