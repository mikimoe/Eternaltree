package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"eternaltree-ps/config"
)

func AESEncrypt(plain string) (string, error) {
	block, err := aes.NewCipher(config.AESKey())
	if err != nil {
		return "", err
	}
	mode := cipher.NewCBCEncrypter(block, config.AESIV())
	src := pkcs7Pad([]byte(plain), block.BlockSize())
	dst := make([]byte, len(src))
	mode.CryptBlocks(dst, src)
	return base64.StdEncoding.EncodeToString(dst), nil
}

func AESDecrypt(b64 string) (string, error) {
	block, err := aes.NewCipher(config.AESKey())
	if err != nil {
		return "", err
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return "", err
	}
	if len(raw)%block.BlockSize() != 0 {
		return "", fmt.Errorf("ciphertext not block-aligned")
	}
	mode := cipher.NewCBCDecrypter(block, config.AESIV())
	dst := make([]byte, len(raw))
	mode.CryptBlocks(dst, raw)
	dst, err = pkcs7Unpad(dst, block.BlockSize())
	if err != nil {
		return "", err
	}
	return string(dst), nil
}

func MD5Hex(s string) string {
	h := md5.Sum([]byte(s))
	return hex.EncodeToString(h[:])
}

func MD5Object(v any) string {
	b, _ := json.Marshal(v)
	return MD5Hex(string(b))
}

// SortKeysAndConcatValues mirrors CommonUtility.SortKeysAndConcatValues:
// sort keys alphabetically, concatenate values, then MD5.
func SteamSign(m map[string]any) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var sb strings.Builder
	for _, k := range keys {
		sb.WriteString(fmt.Sprint(m[k]))
	}
	return MD5Hex(sb.String())
}

type SignBase struct {
	AppID      string `json:"app_id"`
	AppKey     string `json:"app_key"`
	GameID     string `json:"game_id"`
	MerchantID string `json:"merchant_id"`
	ServerID   string `json:"server_id"`
	Timestamp  int64  `json:"timestamp"`
	Version    string `json:"version"`
}

func NewSignBase() SignBase {
	return SignBase{
		AppID:      config.AppIDB64,
		AppKey:     config.AppKeyB64,
		GameID:     config.GameID,
		MerchantID: config.MerchantID,
		ServerID:   config.ServerID,
		Timestamp:  nowUnix(),
		Version:    config.Version,
	}
}

type AccountDataInfo struct {
	Op        int    `json:"op"`
	AuthID    string `json:"auth_id"`
	Code      string `json:"code"`
	CodeToken string `json:"code_token"`
	Password  string `json:"password"`
}

type SdkRequest struct {
	GameID     string `json:"game_id"`
	MerchantID string `json:"merchant_id"`
	ServerID   string `json:"server_id"`
	Time       int64  `json:"time"`
	Sign       string `json:"sign"`
	Payload    string `json:"payload"`
}

func (r SdkRequest) DecryptPayload() (AccountDataInfo, error) {
	var info AccountDataInfo
	plain, err := AESDecrypt(r.Payload)
	if err != nil {
		return info, fmt.Errorf("decrypt payload: %w", err)
	}
	if err := json.Unmarshal([]byte(plain), &info); err != nil {
		return info, fmt.Errorf("unmarshal payload: %w", err)
	}
	return info, nil
}

func (r SdkRequest) VerifySign() bool {
	info, err := r.DecryptPayload()
	if err != nil {
		return false
	}
	return VerifyAccountSign(r.Sign, info, r.Time)
}

type SignAccountData struct {
	SignBase
	Op        int    `json:"op"`
	AuthID    string `json:"auth_id"`
	Code      string `json:"code"`
	CodeToken string `json:"code_token"`
	Password  string `json:"password"`
}

func VerifyAccountSign(sign string, p AccountDataInfo, timestamp int64) bool {
	sd := SignAccountData{
		SignBase: SignBase{
			AppID:      config.AppIDB64,
			AppKey:     config.AppKeyB64,
			GameID:     config.GameID,
			MerchantID: config.MerchantID,
			ServerID:   config.ServerID,
			Timestamp:  timestamp,
			Version:    config.Version,
		},
		Op:        p.Op,
		AuthID:    p.AuthID,
		Code:      p.Code,
		CodeToken: p.CodeToken,
		Password:  p.Password,
	}
	return sign == MD5Object(sd)
}

func GenerateAccessToken(uid int64) string {
	b := make([]byte, 24)
	rand.Read(b)
	return fmt.Sprintf("%d.%s", uid, base64.URLEncoding.EncodeToString(b))
}

func GenerateAccessKey(uid int64) string {
	b := make([]byte, 32)
	rand.Read(b)
	return fmt.Sprintf("ak_%d_%s", uid, hex.EncodeToString(b))
}

func GenerateCodeToken(account string) string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func RandBytes(b []byte) {
	rand.Read(b)
}

type Response struct {
	Code    int    `json:"code"`
	Msg     string `json:"msg"`
	ErrCode int    `json:"errCode,omitempty"`
	ErrMsg  string `json:"errMsg,omitempty"`
	Data    any    `json:"data,omitempty"`
}

func OK(data any) Response {
	return Response{Code: 200, Msg: "ok", Data: data}
}

func Err(code int, msg string) Response {
	return Response{Code: code, Msg: msg, ErrCode: code, ErrMsg: msg}
}

func pkcs7Pad(src []byte, blockSize int) []byte {
	pad := blockSize - len(src)%blockSize
	out := make([]byte, len(src)+pad)
	copy(out, src)
	for i := len(src); i < len(out); i++ {
		out[i] = byte(pad)
	}
	return out
}

func pkcs7Unpad(src []byte, blockSize int) ([]byte, error) {
	if len(src) == 0 || len(src)%blockSize != 0 {
		return nil, fmt.Errorf("invalid padding")
	}
	pad := int(src[len(src)-1])
	if pad < 1 || pad > blockSize {
		return nil, fmt.Errorf("invalid padding length")
	}
	return src[:len(src)-pad], nil
}

func nowUnix() int64 {
	return time.Now().Unix()
}
