package config

import (
	"encoding/base64"
	"fmt"
	"path/filepath"
)

const (
	GameID     = "3"
	MerchantID = "3"
	ServerID   = "3"
	Region     = "1"
	Version    = "1"

	AppIDB64  = "ZjZhZTUzZmQ5MTlkMzc4YTJkZmE0Y2YwZDM4NWQ4ZjU="
	AppKeyB64 = "cDluVGVYWGh2aW1CN1F3bQ=="
)

var (
	aesKey = mustB64Decode(AppIDB64) // 32 bytes
	aesIV  = mustB64Decode(AppKeyB64) // 16 bytes
)

const (
	HTTPPort   = 8080
	HTTPSPort  = 443
	CDNPort    = 8082
	PomeloPort = 8083
)

const (
	PomeloHandshakeVersion = "0.3.0"
	PomeloHandshakeType    = "unity-socket"
	PomeloHeartbeat        = 30
)

const GameVersion = "2.6.101"

var (
	GameRoot   = filepath.Join("..", "..", "..")
	AssetRoot  = filepath.Join(GameRoot, "eternaltree_Data", "StreamingAssets", "aa")
	DataDir    = "data"
	DBPath     = filepath.Join(DataDir, "eternaltree.db")
	JSONDir    = filepath.Join("..", "extract", "data_json")
	CertFile   = "cert.pem"
	KeyFile    = "key.pem"
)

type RemoteConfig struct {
	Apis          []string `json:"apis"`
	Cdns          []string `json:"cdns"`
	Wl            []string `json:"wl"`
	Intercept     []string `json:"intercept"`
	IpWl          []string `json:"ipWl"`
	CheckMaintain bool     `json:"checkMaintaince"`
	SdkURL        string   `json:"sdkUrl"`
	ConnectorHost string   `json:"host"`
	ConnectorPort int      `json:"port"`
}

func DefaultRemoteConfig() RemoteConfig {
	return RemoteConfig{
		Apis:          []string{fmt.Sprintf("http://127.0.0.1:%d", HTTPPort)},
		Cdns:          []string{fmt.Sprintf("http://127.0.0.1:%d", CDNPort)},
		ConnectorHost: "127.0.0.1",
		ConnectorPort: PomeloPort,
		SdkURL:        fmt.Sprintf("http://127.0.0.1:%d/", HTTPPort),
	}
}

func AESKey() []byte { return aesKey }
func AESIV() []byte  { return aesIV }

func mustB64Decode(s string) []byte {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return b
}
