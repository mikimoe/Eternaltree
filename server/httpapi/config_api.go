package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"

	"eternaltree-ps/config"
	"eternaltree-ps/crypto"
)

func (s *Server) versionsJSON(w http.ResponseWriter, r *http.Request) {
	versionKey := "winnew" + config.GameVersion
	resp := map[string]any{
		versionKey: map[string]any{
			"version":         versionKey,
			"appver":          config.GameVersion,
			"api":             []string{"https://l1-prod-version.yjzs.orlesh.com/getConnector.nd"},
			"cdn":             []string{"https://l1-prod-patch.yjzs.orlesh.com/prod/obt/ios"},
			"announcement":    "https://l1-prod-static.yjzs.orlesh.com/notices.json",
			"runmarquee":      "https://l1-prod-static.yjzs.orlesh.com/tickers.json",
			"sdkUrl":          "https://pserver.api.orlesh.com/",
			"checkMaintaince": false,
		},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (s *Server) getConnector(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, crypto.OK(map[string]any{
		"host": "127.0.0.1",
		"port": config.PomeloPort,
	}))
}

func (s *Server) getIntercept(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, crypto.OK([]any{}))
}

func (s *Server) getLastVersion(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, crypto.OK(map[string]any{
		"version":     config.GameVersion,
		"forceUpdate": 0,
		"hotUpdate":   0,
	}))
}

func (s *Server) getSDKConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, crypto.OK(config.DefaultRemoteConfig()))
}

func (s *Server) getCDN(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, crypto.OK([]string{
		fmt.Sprintf("http://127.0.0.1:%d", config.CDNPort),
	}))
}

func (s *Server) getApiList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, crypto.OK([]string{
		fmt.Sprintf("http://127.0.0.1:%d", config.HTTPPort),
	}))
}
