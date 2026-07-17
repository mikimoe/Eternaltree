package pomelo

import (
	"log/slog"
	"sync"
)

type OnlineManager struct {
	mu       sync.RWMutex
	sessions map[int64]*session
}

func NewOnlineManager() *OnlineManager {
	return &OnlineManager{sessions: make(map[int64]*session)}
}

var globalOnline = NewOnlineManager()

func (m *OnlineManager) Register(uid int64, s *session) {
	if uid == 0 || s == nil {
		return
	}
	m.mu.Lock()
	old := m.sessions[uid]
	m.sessions[uid] = s
	m.mu.Unlock()
	if old != nil && old != s {
		slog.Info("online replace", "uid", uid, "remote", old.conn.RemoteAddr())
	}
}

func (m *OnlineManager) Unregister(uid int64) {
	if uid == 0 {
		return
	}
	m.mu.Lock()
	delete(m.sessions, uid)
	m.mu.Unlock()
}

func (m *OnlineManager) PushToUser(uid int64, route string, body []byte) error {
	m.mu.RLock()
	s := m.sessions[uid]
	m.mu.RUnlock()
	if s == nil {
		return nil
	}
	s.send(PkgData, EncodePush(route, body))
	return nil
}

func (m *OnlineManager) PushToUsers(uids []int64, route string, body []byte) {
	encoded := EncodePush(route, body)
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, uid := range uids {
		if s := m.sessions[uid]; s != nil {
			s.send(PkgData, encoded)
		}
	}
}

func (m *OnlineManager) IsOnline(uid int64) bool {
	m.mu.RLock()
	_, ok := m.sessions[uid]
	m.mu.RUnlock()
	return ok
}

func (m *OnlineManager) OnlineCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.sessions)
}

func (m *OnlineManager) OnlineUIDs() []int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]int64, 0, len(m.sessions))
	for uid := range m.sessions {
		out = append(out, uid)
	}
	return out
}
