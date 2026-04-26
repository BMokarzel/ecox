package http

import "net/http"

type Router interface {
	http.Handler
	Mount(pattern string, handler http.Handler)
}
