package pomelo

import (
	"encoding/json"

	"eternaltree-ps/config"
)

func HandshakeResponse() []byte {
	resp := map[string]any{
		"code": 200,
		"sys": map[string]any{
			"heartbeat": config.PomeloHeartbeat,
			"dict":      map[string]any{},
			"protos": map[string]any{
				"server": map[string]any{},
				"client": map[string]any{},
			},
		},
	}
	b, _ := json.Marshal(resp)
	return b
}
