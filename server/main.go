package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"eternaltree-ps/cdn"
	"eternaltree-ps/config"
	"eternaltree-ps/httpapi"
	"eternaltree-ps/pomelo"
	"eternaltree-ps/store"
)

func main() {
	st, err := store.Open()
	if err != nil {
		slog.Error("open store", "err", err)
		os.Exit(1)
	}
	defer st.Close()

	tables, err := config.LoadTables(config.JSONDir)
	if err != nil {
		slog.Error("load config tables", "err", err)
		os.Exit(1)
	}

	router := pomelo.NewRouter()
	pomelo.RegisterHandlers(router, st, tables)
	pomeloSrv := pomelo.NewServer(router, st)
	httpSrv := httpapi.New(st, tables)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := pomeloSrv.ListenAndServe(); err != nil {
			slog.Error("pomelo server stopped", "err", err)
			stop()
		}
	}()

	go func() {
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("http server stopped", "err", err)
			stop()
		}
	}()

	go func() {
		if err := httpSrv.ListenAndServeTLS(); err != nil && err != http.ErrServerClosed {
			slog.Error("https server stopped", "err", err)
			stop()
		}
	}()

	go func() {
		if err := cdn.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("cdn server stopped", "err", err)
			stop()
		}
	}()

	slog.Info("eternaltree private server running",
		"http", config.HTTPPort, "cdn", config.CDNPort, "pomelo", config.PomeloPort,
		"tables", len(tables.Names()))
	<-ctx.Done()
	slog.Info("shutting down")
	pomeloSrv.Close()
}
