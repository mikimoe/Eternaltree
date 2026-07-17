package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"eternaltree-ps/crypto"
	"eternaltree-ps/store"
)

const tokenExpireSeconds = 7 * 24 * 3600
const codeExpireSeconds = 5 * 60

type sendCodeReq struct {
	AuthID string `json:"auth_id"`
	Op     int    `json:"op"`
}

func (s *Server) sendCode(w http.ResponseWriter, r *http.Request) {
	var req sendCodeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusOK, crypto.Err(400, "bad request"))
		return
	}
	if req.AuthID == "" {
		writeJSON(w, http.StatusOK, crypto.Err(400, "auth_id required"))
		return
	}

	codeToken := crypto.GenerateCodeToken(req.AuthID)
	code := gen6DigitCode()

	err := s.store.SetCode(store.Code{
		CodeToken:  codeToken,
		Account:    req.AuthID,
		Op:         req.Op,
		Code:       code,
		ExpireTime: time.Now().Unix() + codeExpireSeconds,
	})
	if err != nil {
		writeJSON(w, http.StatusOK, crypto.Err(500, "store error"))
		return
	}

	writeJSON(w, http.StatusOK, crypto.OK(map[string]any{
		"codeToken":    codeToken,
		"accessExpire": codeExpireSeconds,
	}))
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var req crypto.SdkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusOK, crypto.Err(400, "bad request"))
		return
	}

	info, err := req.DecryptPayload()
	if err != nil {
		writeJSON(w, http.StatusOK, crypto.Err(400, "decrypt failed"))
		return
	}

	if info.AuthID == "" {
		writeJSON(w, http.StatusOK, crypto.Err(400, "auth_id required"))
		return
	}

	exist, err := s.store.FindUser(info.AuthID)
	if err != nil {
		writeJSON(w, http.StatusOK, crypto.Err(500, "store error"))
		return
	}
	if exist != nil {
		writeJSON(w, http.StatusOK, crypto.Err(409, "account already exists"))
		return
	}

	if info.CodeToken != "" {
		c, err := s.store.GetCode(info.CodeToken)
		if err != nil || c == nil || c.Code != info.Code {
			writeJSON(w, http.StatusOK, crypto.Err(400, "invalid code"))
			return
		}
		s.store.RemoveCode(info.CodeToken)
	}

	user, err := s.store.CreateUser(info.AuthID, info.Password)
	if err != nil {
		writeJSON(w, http.StatusOK, crypto.Err(500, "create user failed"))
		return
	}

	token := crypto.GenerateAccessToken(user.ID)
	err = s.store.SetToken(store.Token{
		AccessToken: token,
		UID:         user.ID,
		Account:     user.Account,
		ExpireTime:  time.Now().Unix() + tokenExpireSeconds,
	})
	if err != nil {
		writeJSON(w, http.StatusOK, crypto.Err(500, "store error"))
		return
	}

	writeJSON(w, http.StatusOK, crypto.OK(map[string]any{
		"accessToken":  token,
		"accessExpire": tokenExpireSeconds,
	}))
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req crypto.SdkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusOK, crypto.Err(400, "bad request"))
		return
	}

	info, err := req.DecryptPayload()
	if err != nil {
		writeJSON(w, http.StatusOK, crypto.Err(400, "decrypt failed"))
		return
	}

	user, err := s.store.FindUser(info.AuthID)
	if err != nil {
		writeJSON(w, http.StatusOK, crypto.Err(500, "store error"))
		return
	}
	if user == nil {
		writeJSON(w, http.StatusOK, crypto.Err(404, "account not found"))
		return
	}

	if info.CodeToken != "" {
		c, err := s.store.GetCode(info.CodeToken)
		if err != nil || c == nil || c.Code != info.Code {
			writeJSON(w, http.StatusOK, crypto.Err(400, "invalid code"))
			return
		}
		s.store.RemoveCode(info.CodeToken)
	} else if info.Password != "" && user.Password != "" {
		if info.Password != user.Password {
			writeJSON(w, http.StatusOK, crypto.Err(401, "wrong password"))
			return
		}
	}

	token := crypto.GenerateAccessToken(user.ID)
	err = s.store.SetToken(store.Token{
		AccessToken: token,
		UID:         user.ID,
		Account:     user.Account,
		ExpireTime:  time.Now().Unix() + tokenExpireSeconds,
	})
	if err != nil {
		writeJSON(w, http.StatusOK, crypto.Err(500, "store error"))
		return
	}

	writeJSON(w, http.StatusOK, crypto.OK(map[string]any{
		"accessToken":  token,
		"accessExpire": tokenExpireSeconds,
	}))
}

func (s *Server) detail(w http.ResponseWriter, r *http.Request) {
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

	user, err := s.store.FindUserByID(t.UID)
	if err != nil || user == nil {
		writeJSON(w, http.StatusOK, crypto.Err(404, "user not found"))
		return
	}

	writeJSON(w, http.StatusOK, crypto.OK(map[string]any{
		"userInfo": map[string]any{
			"id":           user.ID,
			"mobile":       user.Mobile,
			"mail":         user.Mail,
			"nickname":     user.Nickname,
			"isRealName":   user.IsRealName,
			"birthday":     user.Birthday,
			"buid":         user.Buid,
			"isBindBuid":   user.IsBindBuid,
			"isBindMobile": user.IsBindMobile,
			"isBindMail":   user.IsBindMail,
			"isBindPsw":    user.IsBindPsw,
		},
	}))
}

func (s *Server) bindBuid(w http.ResponseWriter, r *http.Request) {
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
		Op     int    `json:"op"`
		OpenID string `json:"open_id"`
	}
	if err := json.Unmarshal([]byte(plain), &info); err != nil {
		writeJSON(w, http.StatusOK, crypto.Err(400, "bad payload"))
		return
	}

	err = s.store.UpdateUser(t.Account, map[string]any{
		"buid":         info.OpenID,
		"is_bind_buid": 1,
	})
	if err != nil {
		writeJSON(w, http.StatusOK, crypto.Err(500, "store error"))
		return
	}

	writeJSON(w, http.StatusOK, crypto.OK(nil))
}

func (s *Server) deleteUser(w http.ResponseWriter, r *http.Request) {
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

	err = s.store.DeleteUser(t.Account)
	if err != nil {
		writeJSON(w, http.StatusOK, crypto.Err(500, "store error"))
		return
	}
	s.store.RemoveToken(accessToken)

	writeJSON(w, http.StatusOK, crypto.OK(nil))
}

func authToken(r *http.Request) string {
	v := r.Header.Get("Authorization")
	if v == "" {
		v = r.Header.Get("authorization")
	}
	return strings.TrimSpace(v)
}

func gen6DigitCode() string {
	b := make([]byte, 3)
	crypto.RandBytes(b)
	n := uint32(b[0])<<16 | uint32(b[1])<<8 | uint32(b[2])
	return padZero6(int(n % 1000000))
}

func padZero6(n int) string {
	s := strconv.Itoa(n)
	for len(s) < 6 {
		s = "0" + s
	}
	return s
}
