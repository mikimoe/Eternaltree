package httpapi

import (
	"encoding/json"
	"net/http"

	"eternaltree-ps/crypto"
)

func (s *Server) token(w http.ResponseWriter, r *http.Request) {
	accessToken := authToken(r)
	if accessToken == "" {
		writeJSON(w, http.StatusOK, crypto.Err(401, "no token"))
		return
	}

	t, err := s.store.GetToken(accessToken)
	if err != nil || t == nil {
		writeJSON(w, http.StatusOK, crypto.Err(401, "invalid token"))
		return
	}

	accessKey := crypto.GenerateAccessKey(t.UID)
	err = s.store.SetAccessKey(accessToken, accessKey)
	if err != nil {
		writeJSON(w, http.StatusOK, crypto.Err(500, "store error"))
		return
	}

	writeJSON(w, http.StatusOK, crypto.OK(map[string]any{
		"accessKey": accessKey,
	}))
}

func (s *Server) realNameCheck(w http.ResponseWriter, r *http.Request) {
	accessToken := authToken(r)
	if accessToken == "" {
		writeJSON(w, http.StatusOK, crypto.Err(401, "no token"))
		return
	}

	t, err := s.store.GetToken(accessToken)
	if err != nil || t == nil {
		writeJSON(w, http.StatusOK, crypto.Err(401, "invalid token"))
		return
	}

	var req struct {
		Data string `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusOK, crypto.Err(400, "bad request"))
		return
	}

	plain, err := crypto.AESDecrypt(req.Data)
	if err != nil {
		writeJSON(w, http.StatusOK, crypto.Err(400, "decrypt failed"))
		return
	}

	var info struct {
		Name  string `json:"name"`
		IDNum string `json:"idNum"`
	}
	if err := json.Unmarshal([]byte(plain), &info); err != nil {
		writeJSON(w, http.StatusOK, crypto.Err(400, "bad payload"))
		return
	}

	err = s.store.UpdateUser(t.Account, map[string]any{
		"is_real_name": 1,
		"birthday":     extractBirthdayFromID(info.IDNum),
	})
	if err != nil {
		writeJSON(w, http.StatusOK, crypto.Err(500, "store error"))
		return
	}

	writeJSON(w, http.StatusOK, crypto.OK(map[string]any{
		"isRealName": 1,
	}))
}

func extractBirthdayFromID(idNum string) string {
	if len(idNum) < 14 {
		return ""
	}
	return idNum[6:14]
}
