package store

import "time"

type FriendRequest struct {
	UID       int64  `json:"uid"`
	TargetUID int64  `json:"targetUid"`
	Message   string `json:"message"`
	CreatedAt int64  `json:"createdAt"`
}

func (s *Store) SendFriendRequest(uid, targetUID int64, message string) error {
	_, err := s.db.Exec(
		`INSERT OR IGNORE INTO player_friend_requests (uid, target_uid, message, created_at)
		 VALUES (?, ?, ?, ?)`, uid, targetUID, message, time.Now().Unix())
	return err
}

func (s *Store) GetFriendRequests(uid int64) ([]FriendRequest, error) {
	rows, err := s.db.Query(
		`SELECT uid, target_uid, message, created_at
		 FROM player_friend_requests WHERE target_uid=?`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []FriendRequest
	for rows.Next() {
		var r FriendRequest
		if err := rows.Scan(&r.UID, &r.TargetUID, &r.Message, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) AcceptFriendRequest(uid, targetUID int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().Unix()
	if _, err = tx.Exec(
		`INSERT OR IGNORE INTO player_friends (uid, friend_uid, add_time) VALUES (?, ?, ?)`,
		uid, targetUID, now); err != nil {
		return err
	}
	if _, err = tx.Exec(
		`INSERT OR IGNORE INTO player_friends (uid, friend_uid, add_time) VALUES (?, ?, ?)`,
		targetUID, uid, now); err != nil {
		return err
	}
	if _, err = tx.Exec(
		`DELETE FROM player_friend_requests WHERE uid=? AND target_uid=?`,
		targetUID, uid); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) RejectFriendRequest(uid, targetUID int64) error {
	_, err := s.db.Exec(
		`DELETE FROM player_friend_requests WHERE uid=? AND target_uid=?`,
		targetUID, uid)
	return err
}
