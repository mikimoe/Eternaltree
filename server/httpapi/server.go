package httpapi

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"eternaltree-ps/config"
	"eternaltree-ps/crypto"
	"eternaltree-ps/store"
)

type Server struct {
	store  *store.Store
	tables *config.Tables
	mux    *http.ServeMux
}

func New(s *store.Store, t *config.Tables) *Server {
	srv := &Server{store: s, tables: t, mux: http.NewServeMux()}
	srv.routes()
	return srv
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /getConnector.nd", s.getConnector)
	s.mux.HandleFunc("GET /getIntercept.nd", s.getIntercept)
	s.mux.HandleFunc("GET /getLastVersion.nd", s.getLastVersion)
	s.mux.HandleFunc("GET /getSDKConfig.nd", s.getSDKConfig)
	s.mux.HandleFunc("GET /getCDN.nd", s.getCDN)
	s.mux.HandleFunc("GET /getApiList.nd", s.getApiList)

	s.mux.HandleFunc("POST /usercenter/v2/sendCode", s.sendCode)
	s.mux.HandleFunc("POST /usercenter/v2/register", s.register)
	s.mux.HandleFunc("POST /usercenter/v2/register/sms", s.register)
	s.mux.HandleFunc("POST /usercenter/v2/login", s.login)
	s.mux.HandleFunc("POST /usercenter/v2/login/sms", s.login)
	s.mux.HandleFunc("POST /usercenter/v2/user/detail", s.detail)
	s.mux.HandleFunc("POST /usercenter/v2/bindBuid", s.bindBuid)
	s.mux.HandleFunc("POST /usercenter/v2/deleteUser", s.deleteUser)

	s.mux.HandleFunc("POST /usercenter/v1/user/token", s.token)
	s.mux.HandleFunc("POST /usercenter/v1/user/user/realNameCheck", s.realNameCheck)

	s.mux.HandleFunc("POST /payment/v1/thirdPayment/steamInitTxn", s.steamInitTxn)
	s.mux.HandleFunc("POST /payment/v1/thirdPayment/steamFinalizeTxn", s.steamFinalizeTxn)
	s.mux.HandleFunc("POST /payment/v1/thirdPayment/alipay", s.alipay)
	s.mux.HandleFunc("POST /payment/v1/thirdPayment/wxPay", s.wxPay)

	s.mux.HandleFunc("GET /admin/tables", s.listTables)
	s.mux.HandleFunc("GET /admin/tables/{name}", s.getTable)
	s.mux.HandleFunc("POST /admin/mail/send", s.sendMail)

	s.mux.HandleFunc("GET /versions.json", s.versionsJSON)
}

func (s *Server) ListenAndServe() error {
	addr := fmt.Sprintf(":%d", config.HTTPPort)
	slog.Info("http server starting", "addr", addr)
	return http.ListenAndServe(addr, s.recover(s.cors(s.mux)))
}

func (s *Server) ListenAndServeTLS() error {
	addr := fmt.Sprintf(":%d", config.HTTPSPort)
	slog.Info("https server starting", "addr", addr)
	return http.ListenAndServeTLS(addr, config.CertFile, config.KeyFile, s.recover(s.cors(s.mux)))
}

func (s *Server) recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rv := recover(); rv != nil {
				slog.Error("panic", "err", rv, "stack", string(debug.Stack()))
				writeJSON(w, http.StatusInternalServerError, crypto.Err(500, "internal error"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
