package pomelo

import (
	"encoding/binary"
	"fmt"
)

const (
	MsgRequest  byte = 0
	MsgNotify   byte = 1
	MsgResponse byte = 2
	MsgPush     byte = 3

	RouteLimit = 255
)

type Message struct {
	Type  byte
	ID    uint64
	Route string
	Body  []byte
}

func DecodeMessage(raw []byte) (*Message, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("empty message")
	}
	flag := raw[0]
	msgType := (flag >> 1) & 7
	off := 1

	msg := &Message{Type: msgType}
	switch msgType {
	case MsgRequest:
		id, n := binary.Uvarint(raw[off:])
		if n <= 0 {
			return nil, fmt.Errorf("bad msgId varint")
		}
		msg.ID = id
		off += n
	case MsgNotify:
	default:
		return nil, fmt.Errorf("unexpected message type %d", msgType)
	}

	if flag&1 == 1 {
		return nil, fmt.Errorf("compressed route not supported")
	}
	if off >= len(raw) {
		return nil, fmt.Errorf("missing route length")
	}
	rl := int(raw[off])
	off++
	if off+rl > len(raw) {
		return nil, fmt.Errorf("invalid route length %d", rl)
	}
	msg.Route = string(raw[off : off+rl])
	off += rl
	msg.Body = raw[off:]
	return msg, nil
}

func EncodeResponse(msgID uint64, body []byte) []byte {
	var buf [10]byte
	n := binary.PutUvarint(buf[:], msgID)
	out := make([]byte, 1+n+len(body))
	out[0] = MsgResponse << 1
	copy(out[1:1+n], buf[:n])
	copy(out[1+n:], body)
	return out
}

func EncodePush(route string, body []byte) []byte {
	rl := len(route)
	out := make([]byte, 1+1+rl+len(body))
	out[0] = MsgPush << 1
	out[1] = byte(rl)
	copy(out[2:2+rl], route)
	copy(out[2+rl:], body)
	return out
}
