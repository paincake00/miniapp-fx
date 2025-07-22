package main

import (
	"github.com/paincake00/miniapp-fx/internal/handler"
	"github.com/paincake00/miniapp-fx/internal/server"
	"go.uber.org/fx"
	"net/http"
)

func main() {
	fx.New(fx.Options(fx.Provide(server.NewHttpServer, handler.NewEchoHandler), fx.Invoke(func(*http.Server) {}))).Run()
}
