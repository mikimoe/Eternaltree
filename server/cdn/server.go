package cdn

import (
	"fmt"
	"log/slog"
	"net/http"

	"eternaltree-ps/config"
)

func ListenAndServe() error {
	addr := fmt.Sprintf(":%d", config.CDNPort)
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir(config.AssetRoot)))
	slog.Info("cdn server starting", "addr", addr, "root", config.AssetRoot)
	return http.ListenAndServe(addr, mux)
}
