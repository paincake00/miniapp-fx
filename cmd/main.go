package main

import (
	"github.com/paincake00/miniapp-fx/internal/handler"
	"github.com/paincake00/miniapp-fx/internal/router"
	"github.com/paincake00/miniapp-fx/internal/server"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"net/http"
)

func main() {
	fx.New(
		//fx.WithLogger(
		//	func(log *zap.Logger) fxevent.Logger {
		//		return &fxevent.ZapLogger{Logger: log}
		//	},
		//),
		fx.Options(
			fx.Provide(
				server.NewHttpServer,
				fx.Annotate(
					router.NewServeMux,
					fx.ParamTags(`group:"routes"`),
				),
				AsRoute(handler.NewEchoHandler),
				AsRoute(handler.NewHelloHandler),
				zap.NewExample,
			),
			fx.Invoke(
				func(*http.Server) {},
			),
		),
	).Run()
}

func AsRoute(f any) any {
	return fx.Annotate(
		f,
		fx.As(new(router.Route)),
		fx.ResultTags(`group:"routes"`),
	)
}
