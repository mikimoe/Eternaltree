package pomelo

const (
	PkgHandshake    byte = 1
	PkgHandshakeAck byte = 2
	PkgHeartbeat    byte = 3
	PkgData         byte = 4
	PkgKick         byte = 5

	HeaderLen = 4
)

func EncodePackage(pkgType byte, body []byte) []byte {
	out := make([]byte, HeaderLen+len(body))
	out[0] = pkgType
	n := len(body)
	out[1] = byte(n >> 16)
	out[2] = byte(n >> 8)
	out[3] = byte(n)
	copy(out[HeaderLen:], body)
	return out
}

func DecodeHeader(head [HeaderLen]byte) (pkgType byte, bodyLen int) {
	return head[0], int(head[1])<<16 | int(head[2])<<8 | int(head[3])
}
