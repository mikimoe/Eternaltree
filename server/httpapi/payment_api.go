package httpapi

import (
	"net/http"

	"eternaltree-ps/crypto"
)

func (s *Server) steamInitTxn(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, crypto.OK(map[string]any{
		"tradeNo":  "PS" + generateOrderID(),
		"orderNum": generateOrderID(),
		"status":   "init",
	}))
}

func (s *Server) steamFinalizeTxn(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, crypto.OK(map[string]any{
		"status": "ok",
	}))
}

func (s *Server) alipay(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, crypto.OK(map[string]any{
		"tradeNo": "PS" + generateOrderID(),
		"status":  "ok",
	}))
}

func (s *Server) wxPay(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, crypto.OK(map[string]any{
		"tradeNo": "PS" + generateOrderID(),
		"status":  "ok",
	}))
}

func generateOrderID() string {
	b := make([]byte, 8)
	crypto.RandBytes(b)
	return hexBytes(b)
}

func hexBytes(b []byte) string {
	const hex = "0123456789abcdef"
	out := make([]byte, len(b)*2)
	for i, v := range b {
		out[i*2] = hex[v>>4]
		out[i*2+1] = hex[v&0x0f]
	}
	return string(out)
}
