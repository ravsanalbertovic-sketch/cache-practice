package infrasturcture

import (
	"context"
	"net/http"
	api "ravsanalbertovic-sketch/cache-practice/practice-1/internal/api"
	"ravsanalbertovic-sketch/cache-practice/practice-1/internal/basic"
	"time"
)

func NewServer(ctx context.Context, h *api.Handler, whichCacheUse string) (*http.Server, error) {
	serveMux := http.NewServeMux()
	serveMux.Handle("POST /products", h.Create)
	serveMux.Handle("GET /products", h.GetAll)
	serveMux.Handle("GET /products/{id}", h.Get)
	serveMux.Handle("PUT /products/{id}", h.Update)
	serveMux.Handle("DELETE /products/{id}", h.Delete)
	addr := ""
	switch whichCacheUse {
	case basic.CacheAside:
		addr = "localhost:8081"
	case basic.ThunderingHerd:
		addr = "localhost:8080"
	}
	server := &http.Server{
		Addr:         addr,
		Handler:      serveMux,
		ReadTimeout:  time.Second * 3,
		WriteTimeout: time.Second * 3,
		IdleTimeout:  time.Second * 5,
	}
	return server, nil
}
