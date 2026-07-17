package pomelo

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"
	"time"

	"eternaltree-ps/config"
	"eternaltree-ps/store"
)

const maxBodyLen = 16 * 1024 * 1024

type Server struct {
	router *Router
	store  *store.Store
	ln     net.Listener
}

func NewServer(router *Router, st *store.Store) *Server {
	return &Server{router: router, store: st}
}

func (s *Server) ListenAndServe() error {
	addr := fmt.Sprintf(":%d", config.PomeloPort)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}
	s.ln = ln
	slog.Info("pomelo server starting", "addr", addr)
	for {
		c, err := ln.Accept()
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			return err
		}
		go s.handleConn(c)
	}
}

func (s *Server) Close() error {
	if s.ln == nil {
		return nil
	}
	return s.ln.Close()
}

type session struct {
	conn   net.Conn
	rd     *bufio.Reader
	router *Router
	wmu    sync.Mutex
	uid    int64
}

func (s *Server) handleConn(c net.Conn) {
	defer func() {
		if r := recover(); r != nil {
			slog.Warn("pomelo conn panic", "remote", c.RemoteAddr(), "err", r)
		}
	}()
	slog.Info("pomelo conn accepted", "remote", c.RemoteAddr())
	ss := &session{conn: c, rd: bufio.NewReaderSize(c, 32*1024), router: s.router}
	defer func() {
		if ss.uid != 0 {
			globalOnline.Unregister(ss.uid)
		}
		c.Close()
	}()
	deadline := time.Duration(config.PomeloHeartbeat*2+10) * time.Second
	remote := c.RemoteAddr().String()

	for {
		_ = c.SetReadDeadline(time.Now().Add(deadline))
		pkgType, body, err := ss.readPackage()
		if err != nil {
			if err != io.EOF {
				slog.Info("pomelo conn closed", "remote", remote, "err", err)
			}
			return
		}
		switch pkgType {
		case PkgHandshake:
			hs := HandshakeResponse()
			slog.Info("pomelo handshake req", "remote", remote, "reqBody", string(body))
			slog.Info("pomelo handshake resp", "remote", remote, "respBody", string(hs))
			ss.send(PkgHandshake, hs)
		case PkgHandshakeAck:
			slog.Info("pomelo handshake ack", "remote", remote)
		case PkgHeartbeat:
			ss.send(PkgHeartbeat, nil)
		case PkgData:
			ss.handleData(body)
		case PkgKick:
			slog.Info("pomelo kick", "remote", remote)
			return
		default:
			slog.Warn("pomelo unknown pkg type", "type", pkgType, "remote", remote)
		}
	}
}

func (s *session) readPackage() (byte, []byte, error) {
	var head [HeaderLen]byte
	if _, err := io.ReadFull(s.rd, head[:]); err != nil {
		return 0, nil, err
	}
	pkgType, bodyLen := DecodeHeader(head)
	if bodyLen < 0 || bodyLen > maxBodyLen {
		return 0, nil, fmt.Errorf("invalid body length %d", bodyLen)
	}
	body := make([]byte, bodyLen)
	if bodyLen > 0 {
		if _, err := io.ReadFull(s.rd, body); err != nil {
			return 0, nil, err
		}
	}
	return pkgType, body, nil
}

func (s *session) send(pkgType byte, body []byte) {
	s.wmu.Lock()
	defer s.wmu.Unlock()
	_, _ = s.conn.Write(EncodePackage(pkgType, body))
}

func (s *session) handleData(body []byte) {
	msg, err := DecodeMessage(body)
	if err != nil {
		slog.Warn("pomelo decode message", "err", err, "raw", body)
		return
	}
	slog.Info("pomelo req", "route", msg.Route, "msgId", msg.ID, "type", msg.Type, "body", string(msg.Body))
	ctx := &Context{
		Msg: msg,
		UID: s.uid,
		push: func(route string, b []byte) {
			s.send(PkgData, EncodePush(route, b))
		},
	}
	resp, err := s.router.Handle(ctx)
	if err != nil {
		slog.Warn("pomelo route handler", "route", msg.Route, "err", err)
		resp = map[string]any{"code": 500, "msg": err.Error()}
	}
	if resp != nil && ctx.UID != 0 && ctx.UID != s.uid {
		if s.uid != 0 {
			globalOnline.Unregister(s.uid)
		}
		s.uid = ctx.UID
		globalOnline.Register(s.uid, s)
	}
	if msg.Type == MsgNotify {
		return
	}
	respBody, err := json.Marshal(resp)
	if err != nil {
		return
	}
	encoded := EncodeResponse(msg.ID, respBody)
	slog.Info("pomelo resp", "route", msg.Route, "msgId", msg.ID, "body", string(respBody), "encodedHex", fmt.Sprintf("%x", encoded))
	s.send(PkgData, encoded)
}
