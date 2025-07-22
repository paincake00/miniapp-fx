package router

import (
	"github.com/paincake00/miniapp-fx/internal/handler"
	"net/http"
)

func NewServeMux(echo *handler.EchoHandler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("/echo", echo)
	return mux
}
