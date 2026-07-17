package store

import "time"

type ChatMessage struct {
	ID        int64
	FromUID   int64
	ToUID     int64
	Content   string
	CreatedAt int64
}

func (s *Store) SaveChatMessage(fromUID, toUID int64, content string) (ChatMessage, error) {
	now := time.Now().Unix()
	res, err := s.db.Exec(
		`INSERT INTO player_chat_messages (from_uid, to_uid, content, created_at) VALUES (?, ?, ?, ?)`,
		fromUID, toUID, content, now)
	if err != nil {
		return ChatMessage{}, err
	}
	id, _ := res.LastInsertId()
	return ChatMessage{ID: id, FromUID: fromUID, ToUID: toUID, Content: content, CreatedAt: now}, nil
}

func (s *Store) GetChatHistory(uid, peerUID int64, limit int) ([]ChatMessage, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.db.Query(
		`SELECT id, from_uid, to_uid, content, created_at FROM player_chat_messages
		 WHERE (from_uid=? AND to_uid=?) OR (from_uid=? AND to_uid=?)
		 ORDER BY created_at DESC LIMIT ?`,
		uid, peerUID, peerUID, uid, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ChatMessage
	for rows.Next() {
		var m ChatMessage
		if err := rows.Scan(&m.ID, &m.FromUID, &m.ToUID, &m.Content, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) DeleteChatMessage(uid, messageID int64) error {
	_, err := s.db.Exec(
		`DELETE FROM player_chat_messages WHERE id=? AND (from_uid=? OR to_uid=?)`,
		messageID, uid, uid)
	return err
}

func (s *Store) GetPlayerRank(limit int) ([]PlayerRankEntry, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := s.db.Query(
		`SELECT r.uid, r.role_name, r.exp, r.legend_rank, r.current_icon_id, r.current_head_id
		 FROM player_roles r
		 WHERE r.role_name != ''
		 ORDER BY r.exp DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PlayerRankEntry
	for rows.Next() {
		var e PlayerRankEntry
		if err := rows.Scan(&e.UID, &e.RoleName, &e.Exp, &e.LegendRank, &e.IconID, &e.HeadID); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

type PlayerRankEntry struct {
	UID        int64
	RoleName   string
	Exp        int
	LegendRank int
	IconID     int
	HeadID     int
}
