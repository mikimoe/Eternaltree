package store

import (
	"database/sql"
	"encoding/json"
	"time"
)

func (s *Store) GetTasks(uid int64) ([]PlayerTask, error) {
	rows, err := s.db.Query(
		`SELECT task_id, status, progress, take_flag FROM player_tasks WHERE uid=?`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PlayerTask
	for rows.Next() {
		var t PlayerTask
		if err := rows.Scan(&t.TaskID, &t.Status, &t.Progress, &t.TakeFlag); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) UpsertTask(uid int64, taskID int64, status, progress, takeFlag int) error {
	_, err := s.db.Exec(
		`INSERT INTO player_tasks (uid, task_id, status, progress, take_flag)
		 VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT(uid, task_id) DO UPDATE SET status=excluded.status,
			progress=excluded.progress, take_flag=excluded.take_flag`,
		uid, taskID, status, progress, takeFlag)
	return err
}

func (s *Store) UpdateTaskProgress(uid int64, taskID int64, progress int) error {
	_, err := s.db.Exec(
		`INSERT INTO player_tasks (uid, task_id, progress) VALUES (?, ?, ?)
		 ON CONFLICT(uid, task_id) DO UPDATE SET progress=excluded.progress`,
		uid, taskID, progress)
	return err
}

func (s *Store) TakeTaskAward(uid int64, taskID int64) error {
	_, err := s.db.Exec(
		`UPDATE player_tasks SET take_flag=1 WHERE uid=? AND task_id=?`, uid, taskID)
	return err
}

func (s *Store) GetSignin(uid int64) (*PlayerSignin, error) {
	var si PlayerSignin
	err := s.db.QueryRow(
		`SELECT day_sign_count, last_sign_time, total_sign_count FROM player_signin WHERE uid=?`, uid).
		Scan(&si.DaySignCount, &si.LastSignTime, &si.TotalSignCount)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &si, err
}

func (s *Store) UpsertSignin(uid int64, si PlayerSignin) error {
	_, err := s.db.Exec(
		`INSERT INTO player_signin (uid, day_sign_count, last_sign_time, total_sign_count)
		 VALUES (?, ?, ?, ?)
		 ON CONFLICT(uid) DO UPDATE SET day_sign_count=excluded.day_sign_count,
			last_sign_time=excluded.last_sign_time, total_sign_count=excluded.total_sign_count`,
		uid, si.DaySignCount, si.LastSignTime, si.TotalSignCount)
	return err
}

func (s *Store) AddGachaRecord(uid int64, rec GachaRecord) error {
	_, err := s.db.Exec(
		`INSERT INTO player_gacha_records (uid, gacha_id, char_id, summon_id, time)
		 VALUES (?, ?, ?, ?, ?)`,
		uid, rec.GachaID, rec.CharID, rec.SummonID, rec.Time)
	return err
}

func (s *Store) GetGachaRecords(uid int64, gachaID int, limit int) ([]GachaRecord, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.Query(
		`SELECT gacha_id, char_id, summon_id, time FROM player_gacha_records
		 WHERE uid=? AND (?>0 AND gacha_id=? OR ?=0) ORDER BY time DESC LIMIT ?`,
		uid, gachaID, gachaID, gachaID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GachaRecord
	for rows.Next() {
		var r GachaRecord
		if err := rows.Scan(&r.GachaID, &r.CharID, &r.SummonID, &r.Time); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

type StorePurchase struct {
	StoreID     int
	BoughtCount int
	RefreshTime int64
}

func (s *Store) GetStoreDaily(uid int64) ([]StorePurchase, error) {
	return s.getStorePurchases(uid, "player_store_daily")
}

func (s *Store) GetStoreWeekly(uid int64) ([]StorePurchase, error) {
	return s.getStorePurchases(uid, "player_store_weekly")
}

func (s *Store) getStorePurchases(uid int64, table string) ([]StorePurchase, error) {
	rows, err := s.db.Query(
		`SELECT store_id, bought_count, refresh_time FROM `+table+` WHERE uid=?`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StorePurchase
	for rows.Next() {
		var p StorePurchase
		if err := rows.Scan(&p.StoreID, &p.BoughtCount, &p.RefreshTime); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) IncrStoreDaily(uid int64, storeID int) (int, error) {
	return s.incrStorePurchase(uid, storeID, "player_store_daily")
}

func (s *Store) IncrStoreWeekly(uid int64, storeID int) (int, error) {
	return s.incrStorePurchase(uid, storeID, "player_store_weekly")
}

func (s *Store) incrStorePurchase(uid int64, storeID int, table string) (int, error) {
	now := time.Now().Unix()
	_, err := s.db.Exec(
		`INSERT INTO `+table+` (uid, store_id, bought_count, refresh_time) VALUES (?, ?, 1, ?)
		 ON CONFLICT(uid, store_id) DO UPDATE SET bought_count=bought_count+1`,
		uid, storeID, now)
	if err != nil {
		return 0, err
	}
	var count int
	err = s.db.QueryRow(
		`SELECT bought_count FROM `+table+` WHERE uid=? AND store_id=?`, uid, storeID).Scan(&count)
	return count, err
}

func (s *Store) GetMails(uid int64) ([]PlayerMail, error) {
	rows, err := s.db.Query(
		`SELECT mail_id, type, title, content, send_time, read_flag, recv_flag, attachments
		 FROM player_mails WHERE uid=? ORDER BY send_time DESC`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PlayerMail
	for rows.Next() {
		var m PlayerMail
		if err := rows.Scan(&m.MailID, &m.Type, &m.Title, &m.Content,
			&m.SendTime, &m.ReadFlag, &m.RecvFlag, &m.Attachments); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) InsertMail(uid int64, m PlayerMail) error {
	_, err := s.db.Exec(
		`INSERT INTO player_mails (uid, mail_id, type, title, content, send_time, read_flag, recv_flag, attachments)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		uid, m.MailID, m.Type, m.Title, m.Content, m.SendTime, m.ReadFlag, m.RecvFlag, m.Attachments)
	return err
}

func (s *Store) ReadMail(uid int64, mailID int64) error {
	_, err := s.db.Exec(
		`UPDATE player_mails SET read_flag=1 WHERE uid=? AND mail_id=?`, uid, mailID)
	return err
}

func (s *Store) RecvMailAttach(uid int64, mailID int64) error {
	_, err := s.db.Exec(
		`UPDATE player_mails SET read_flag=1, recv_flag=1 WHERE uid=? AND mail_id=?`, uid, mailID)
	return err
}

func (s *Store) RecvAllMailAttach(uid int64) error {
	_, err := s.db.Exec(
		`UPDATE player_mails SET read_flag=1, recv_flag=1 WHERE uid=? AND recv_flag=0`, uid)
	return err
}

func (s *Store) DeleteMail(uid int64, mailID int64) error {
	_, err := s.db.Exec(`DELETE FROM player_mails WHERE uid=? AND mail_id=?`, uid, mailID)
	return err
}

func (s *Store) HasNewMail(uid int64) (bool, error) {
	var c int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM player_mails WHERE uid=? AND read_flag=0`, uid).Scan(&c)
	return c > 0, err
}

func (s *Store) GetMailAttachments(uid int64, mailID int64) (string, error) {
	var attachments string
	err := s.db.QueryRow(
		`SELECT attachments FROM player_mails WHERE uid=? AND mail_id=?`, uid, mailID).Scan(&attachments)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return attachments, err
}

func (s *Store) GetUnclaimedMails(uid int64) ([]PlayerMail, error) {
	rows, err := s.db.Query(
		`SELECT mail_id, type, title, content, send_time, read_flag, recv_flag, attachments
		 FROM player_mails WHERE uid=? AND recv_flag=0 AND attachments != '[]' AND attachments != ''
		 ORDER BY send_time ASC`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PlayerMail
	for rows.Next() {
		var m PlayerMail
		if err := rows.Scan(&m.MailID, &m.Type, &m.Title, &m.Content,
			&m.SendTime, &m.ReadFlag, &m.RecvFlag, &m.Attachments); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) SendSystemMail(uid int64, mailID int64, mailType int, title, content, attachments string) error {
	now := time.Now().Unix()
	_, err := s.db.Exec(
		`INSERT INTO player_mails (uid, mail_id, type, title, content, send_time, read_flag, recv_flag, attachments)
		 VALUES (?, ?, ?, ?, ?, ?, 0, 0, ?)`,
		uid, mailID, mailType, title, content, now, attachments)
	return err
}

func (s *Store) SendBatchMail(uids []int64, mailID int64, mailType int, title, content, attachments string) (int, error) {
	sent := 0
	for _, uid := range uids {
		if err := s.SendSystemMail(uid, mailID, mailType, title, content, attachments); err != nil {
			continue
		}
		sent++
	}
	return sent, nil
}

func (s *Store) GetFriends(uid int64) ([]PlayerFriend, error) {
	rows, err := s.db.Query(
		`SELECT friend_uid, remark, add_time FROM player_friends WHERE uid=?`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PlayerFriend
	for rows.Next() {
		var f PlayerFriend
		if err := rows.Scan(&f.FriendUID, &f.Remark, &f.AddTime); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *Store) AddFriend(uid int64, friendUID int64, remark string) error {
	_, err := s.db.Exec(
		`INSERT OR IGNORE INTO player_friends (uid, friend_uid, remark, add_time) VALUES (?, ?, ?, ?)`,
		uid, friendUID, remark, time.Now().Unix())
	return err
}

func (s *Store) DeleteFriend(uid int64, friendUID int64) error {
	_, err := s.db.Exec(`DELETE FROM player_friends WHERE uid=? AND friend_uid=?`, uid, friendUID)
	return err
}

func (s *Store) SetFriendRemark(uid int64, friendUID int64, remark string) error {
	_, err := s.db.Exec(
		`UPDATE player_friends SET remark=? WHERE uid=? AND friend_uid=?`, remark, uid, friendUID)
	return err
}

func (s *Store) GetBlacklist(uid int64) ([]PlayerFriend, error) {
	rows, err := s.db.Query(
		`SELECT target_uid, '', add_time FROM player_blacklist WHERE uid=?`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PlayerFriend
	for rows.Next() {
		var f PlayerFriend
		if err := rows.Scan(&f.FriendUID, &f.Remark, &f.AddTime); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *Store) AddBlacklist(uid int64, targetUID int64) error {
	_, err := s.db.Exec(
		`INSERT OR IGNORE INTO player_blacklist (uid, target_uid, add_time) VALUES (?, ?, ?)`,
		uid, targetUID, time.Now().Unix())
	return err
}

func (s *Store) DeleteBlacklist(uid int64, targetUID int64) error {
	_, err := s.db.Exec(`DELETE FROM player_blacklist WHERE uid=? AND target_uid=?`, uid, targetUID)
	return err
}

func (s *Store) GetExpeditions(uid int64) ([]PlayerExpedition, error) {
	rows, err := s.db.Query(
		`SELECT expedition_id, start_time, end_time, char_ids FROM player_expeditions WHERE uid=?`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PlayerExpedition
	for rows.Next() {
		var e PlayerExpedition
		var charIDs string
		if err := rows.Scan(&e.ExpeditionID, &e.StartTime, &e.EndTime, &charIDs); err != nil {
			return nil, err
		}
		json.Unmarshal([]byte(charIDs), &e.CharIDs)
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) UpsertExpedition(uid int64, e PlayerExpedition) error {
	charIDs, _ := json.Marshal(e.CharIDs)
	_, err := s.db.Exec(
		`INSERT INTO player_expeditions (uid, expedition_id, start_time, end_time, char_ids)
		 VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT(uid, expedition_id) DO UPDATE SET start_time=excluded.start_time,
			end_time=excluded.end_time, char_ids=excluded.char_ids`,
		uid, e.ExpeditionID, e.StartTime, e.EndTime, string(charIDs))
	return err
}

func (s *Store) DeleteExpedition(uid int64, expeditionID int) error {
	_, err := s.db.Exec(
		`DELETE FROM player_expeditions WHERE uid=? AND expedition_id=?`, uid, expeditionID)
	return err
}

func (s *Store) GetProgress(uid int64, key string) (int, error) {
	var v int
	err := s.db.QueryRow(
		`SELECT value FROM player_progress WHERE uid=? AND key=?`, uid, key).Scan(&v)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return v, err
}

func (s *Store) SetProgress(uid int64, key string, value int) error {
	_, err := s.db.Exec(
		`INSERT INTO player_progress (uid, key, value) VALUES (?, ?, ?)
		 ON CONFLICT(uid, key) DO UPDATE SET value=excluded.value`,
		uid, key, value)
	return err
}

func (s *Store) GetRaidSession(uid int64) (*RaidSession, error) {
	var rs RaidSession
	var state string
	err := s.db.QueryRow(
		`SELECT raid_type, raid_id, stage, turn, state, updated FROM raid_sessions WHERE uid=?`, uid).
		Scan(&rs.RaidType, &rs.RaidID, &rs.Stage, &rs.Turn, &state, &rs.Updated)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	rs.UID = uid
	rs.State = state
	return &rs, err
}

func (s *Store) SaveRaidSession(rs RaidSession) error {
	_, err := s.db.Exec(
		`INSERT INTO raid_sessions (uid, raid_type, raid_id, stage, turn, state, updated)
		 VALUES (?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(uid) DO UPDATE SET raid_type=excluded.raid_type, raid_id=excluded.raid_id,
			stage=excluded.stage, turn=excluded.turn, state=excluded.state, updated=excluded.updated`,
		rs.UID, rs.RaidType, rs.RaidID, rs.Stage, rs.Turn, rs.State, time.Now().Unix())
	return err
}

func (s *Store) DeleteRaidSession(uid int64) error {
	_, err := s.db.Exec(`DELETE FROM raid_sessions WHERE uid=?`, uid)
	return err
}
