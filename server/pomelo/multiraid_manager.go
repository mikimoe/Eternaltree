package pomelo

import (
	"fmt"
	"sync"
	"time"

	"eternaltree-ps/config"
	"eternaltree-ps/pomelo/battle"
)

type MultiRaidRoom struct {
	ID         string
	RaidID     int
	StageID    int
	OwnerUID   int64
	Members    map[int64]*MultiRaidMember
	Status     int
	Settings   map[string]any
	CreatedAt  int64
	TeamMode   bool
	Battle     *battle.BattleSession
	BattleType string
}

type MultiRaidMember struct {
	UID      int64
	Ready    bool
	Pos      int
	JoinedAt int64
}

type MultiRaidManager struct {
	mu         sync.RWMutex
	rooms      map[string]*MultiRaidRoom
	playerRoom map[int64]string
	seq        int64
}

func NewMultiRaidManager() *MultiRaidManager {
	return &MultiRaidManager{
		rooms:      make(map[string]*MultiRaidRoom),
		playerRoom: make(map[int64]string),
	}
}

func (m *MultiRaidManager) CreateRoom(ownerUID int64, raidID int, teamMode bool) (*MultiRaidRoom, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.playerRoom[ownerUID]; ok {
		return nil, fmt.Errorf("already in a room")
	}
	m.seq++
	roomID := fmt.Sprintf("R%d%d", m.seq, time.Now().Unix())
	room := &MultiRaidRoom{
		ID:        roomID,
		RaidID:    raidID,
		OwnerUID:  ownerUID,
		Members:   map[int64]*MultiRaidMember{ownerUID: {UID: ownerUID, Pos: 0, JoinedAt: time.Now().Unix()}},
		Settings:  map[string]any{},
		CreatedAt: time.Now().Unix(),
		TeamMode:  teamMode,
	}
	m.rooms[roomID] = room
	m.playerRoom[ownerUID] = roomID
	return room, nil
}

func (m *MultiRaidManager) JoinRoom(roomID string, uid int64) (*MultiRaidRoom, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.playerRoom[uid]; ok {
		return nil, fmt.Errorf("already in a room")
	}
	room, ok := m.rooms[roomID]
	if !ok {
		return nil, fmt.Errorf("room not found")
	}
	pos := len(room.Members)
	room.Members[uid] = &MultiRaidMember{UID: uid, Pos: pos, JoinedAt: time.Now().Unix()}
	m.playerRoom[uid] = roomID
	return room, nil
}

func (m *MultiRaidManager) LeaveRoom(uid int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	roomID, ok := m.playerRoom[uid]
	if !ok {
		return fmt.Errorf("not in a room")
	}
	room := m.rooms[roomID]
	delete(room.Members, uid)
	delete(m.playerRoom, uid)
	if len(room.Members) == 0 {
		delete(m.rooms, roomID)
	} else if room.OwnerUID == uid {
		for nextUID := range room.Members {
			room.OwnerUID = nextUID
			break
		}
	}
	return nil
}

func (m *MultiRaidManager) DismissRoom(roomID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	room, ok := m.rooms[roomID]
	if !ok {
		return fmt.Errorf("room not found")
	}
	for uid := range room.Members {
		delete(m.playerRoom, uid)
	}
	delete(m.rooms, roomID)
	return nil
}

func (m *MultiRaidManager) DismissByOwner(ownerUID int64) error {
	m.mu.RLock()
	roomID, ok := m.playerRoom[ownerUID]
	m.mu.RUnlock()
	if !ok {
		return fmt.Errorf("not in a room")
	}
	return m.DismissRoom(roomID)
}

func (m *MultiRaidManager) TransferOwner(fromUID, toUID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	roomID, ok := m.playerRoom[fromUID]
	if !ok {
		return fmt.Errorf("not in a room")
	}
	room := m.rooms[roomID]
	if room.OwnerUID != fromUID {
		return fmt.Errorf("not owner")
	}
	if _, ok := room.Members[toUID]; !ok {
		return fmt.Errorf("target not in room")
	}
	room.OwnerUID = toUID
	return nil
}

func (m *MultiRaidManager) SetReady(uid int64, ready bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	roomID, ok := m.playerRoom[uid]
	if !ok {
		return fmt.Errorf("not in a room")
	}
	room := m.rooms[roomID]
	member := room.Members[uid]
	if member == nil {
		return fmt.Errorf("member not found")
	}
	member.Ready = ready
	return nil
}

func (m *MultiRaidManager) KickPlayer(ownerUID, targetUID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	roomID, ok := m.playerRoom[ownerUID]
	if !ok {
		return fmt.Errorf("not in a room")
	}
	room := m.rooms[roomID]
	if room.OwnerUID != ownerUID {
		return fmt.Errorf("not owner")
	}
	if _, ok := room.Members[targetUID]; !ok {
		return fmt.Errorf("target not in room")
	}
	delete(room.Members, targetUID)
	delete(m.playerRoom, targetUID)
	return nil
}

func (m *MultiRaidManager) SetMemberPos(uid int64, pos int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	roomID, ok := m.playerRoom[uid]
	if !ok {
		return fmt.Errorf("not in a room")
	}
	room := m.rooms[roomID]
	member := room.Members[uid]
	if member == nil {
		return fmt.Errorf("member not found")
	}
	member.Pos = pos
	return nil
}

func (m *MultiRaidManager) SetStatus(uid int64, status int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	roomID, ok := m.playerRoom[uid]
	if !ok {
		return fmt.Errorf("not in a room")
	}
	room := m.rooms[roomID]
	if room.OwnerUID != uid {
		return fmt.Errorf("not owner")
	}
	room.Status = status
	return nil
}

func (m *MultiRaidManager) UpdateSettings(uid int64, settings map[string]any) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	roomID, ok := m.playerRoom[uid]
	if !ok {
		return fmt.Errorf("not in a room")
	}
	room := m.rooms[roomID]
	if room.OwnerUID != uid {
		return fmt.Errorf("not owner")
	}
	for k, v := range settings {
		room.Settings[k] = v
	}
	return nil
}

func (m *MultiRaidManager) GetRoom(roomID string) *MultiRaidRoom {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.rooms[roomID]
}

func (m *MultiRaidManager) GetPlayerRoom(uid int64) *MultiRaidRoom {
	m.mu.RLock()
	defer m.mu.RUnlock()
	roomID, ok := m.playerRoom[uid]
	if !ok {
		return nil
	}
	return m.rooms[roomID]
}

func (m *MultiRaidManager) SearchRooms(keyword string) []*MultiRaidRoom {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*MultiRaidRoom, 0, len(m.rooms))
	for _, r := range m.rooms {
		out = append(out, r)
	}
	return out
}

func (m *MultiRaidManager) ListRooms() []*MultiRaidRoom {
	return m.SearchRooms("")
}

func roomToMap(r *MultiRaidRoom) map[string]any {
	if r == nil {
		return nil
	}
	members := make([]map[string]any, 0, len(r.Members))
	for _, mem := range r.Members {
		members = append(members, map[string]any{
			"uid":      uint(mem.UID),
			"ready":    mem.Ready,
			"pos":      uint(mem.Pos),
			"joinedAt": int(mem.JoinedAt),
		})
	}
	return map[string]any{
		"roomId":    r.ID,
		"raidId":    uint(r.RaidID),
		"ownerUid":  uint(r.OwnerUID),
		"members":   members,
		"status":    uint(r.Status),
		"teamMode":  r.TeamMode,
		"createdAt": int(r.CreatedAt),
		"settings":  r.Settings,
	}
}

var globalMultiRaidManager = NewMultiRaidManager()

func (m *MultiRaidManager) StartBattle(uid int64, t *config.Tables, raidType string, raidID, stageID int, party []battle.PartyMember) (*MultiRaidRoom, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	roomID, ok := m.playerRoom[uid]
	if !ok {
		return nil, fmt.Errorf("not in a room")
	}
	room := m.rooms[roomID]
	if room.OwnerUID != uid {
		return nil, fmt.Errorf("not owner")
	}
	if room.Battle != nil {
		return room, nil
	}
	sess, err := battle.NewBattleSession(t, raidType, raidID, stageID, party)
	if err != nil {
		return nil, err
	}
	room.Battle = sess
	room.BattleType = raidType
	room.StageID = stageID
	room.Status = 1
	return room, nil
}

func (m *MultiRaidManager) GetBattle(uid int64) *battle.BattleSession {
	m.mu.RLock()
	defer m.mu.RUnlock()
	roomID, ok := m.playerRoom[uid]
	if !ok {
		return nil
	}
	room := m.rooms[roomID]
	if room == nil {
		return nil
	}
	return room.Battle
}

func (m *MultiRaidManager) GetBattleRoom(uid int64) *MultiRaidRoom {
	m.mu.RLock()
	defer m.mu.RUnlock()
	roomID, ok := m.playerRoom[uid]
	if !ok {
		return nil
	}
	return m.rooms[roomID]
}

func (m *MultiRaidManager) MemberUIDs(uid int64) []int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	roomID, ok := m.playerRoom[uid]
	if !ok {
		return nil
	}
	room := m.rooms[roomID]
	if room == nil {
		return nil
	}
	out := make([]int64, 0, len(room.Members))
	for uid := range room.Members {
		out = append(out, uid)
	}
	return out
}

func (m *MultiRaidManager) EndBattle(uid int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	roomID, ok := m.playerRoom[uid]
	if !ok {
		return
	}
	room := m.rooms[roomID]
	if room == nil {
		return
	}
	if room.OwnerUID != uid {
		return
	}
	room.Battle = nil
	room.Status = 0
}

func (m *MultiRaidManager) RoomMemberUIDs(roomID string) []int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	room, ok := m.rooms[roomID]
	if !ok {
		return nil
	}
	out := make([]int64, 0, len(room.Members))
	for uid := range room.Members {
		out = append(out, uid)
	}
	return out
}
