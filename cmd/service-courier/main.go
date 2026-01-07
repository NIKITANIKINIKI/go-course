package main

import (
	"context"
	"os/signal"
	"syscall"

	"github.com/spf13/pflag"

	"service-courier/internal/config"
	"service-courier/internal/httpserver"
	"service-courier/pkg/logger"
)

func main(){
	var portFlag string
	pflag.StringVar(&portFlag, "port", "", "HTTP server port")
	pflag.Parse()

	cfg, err := config.Load(portFlag)
	if err!=nil{
		panic(err)
	}

	router := httpserver.NewRouter()
	server := httpserver.New(":"+cfg.Port, router)

	ctx, stop :=signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	go func(){
		if err:=server.Start(); err!=nil{
			logger.Info("HTTP server stopped")
		}
	}()

	<-ctx.Done()
	logger.Info("Shutting down service-courier")

	if err:=server.Shutdown(context.Background()); err!=nil{
		logger.Info("Error during shutdown: " + err.Error())
	}
}
