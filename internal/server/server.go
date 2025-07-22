package server

import (
	"context"
	"github.com/paincake00/miniapp-fx/internal/handler"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"net"
	"net/http"
)

// NewHttpServer начнет прием и обработку запросов
// при старте Fx приложения
func NewHttpServer(lc fx.Lifecycle, mux *handler.EchoHandler, log *zap.Logger) *http.Server {
	srv := &http.Server{Addr: ":8080", Handler: mux}
	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			ln, err := net.Listen("tcp", srv.Addr)
			if err != nil {
				return err
			}
			log.Info("Starting HTTP server at ", zap.String("addr", srv.Addr))
			go srv.Serve(ln)
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return srv.Shutdown(ctx)
		},
	})
	return srv
}
