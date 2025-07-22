package router

import "net/http"

type Route interface {
	http.Handler // embed ServeHTTP(w, r)

	Pattern() string
}
