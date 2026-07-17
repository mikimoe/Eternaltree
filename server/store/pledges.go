package store

type PlayerPledge struct {
	CharacterID int `json:"characterId"`
	Slot        int `json:"slot"`
	PledgeID    int `json:"pledgeId"`
	Locked      int `json:"locked"`
}

func (s *Store) GetPledges(uid int64) ([]PlayerPledge, error) {
	rows, err := s.db.Query(
		`SELECT character_id, slot, pledge_id, locked
		 FROM player_pledges WHERE uid=?`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PlayerPledge
	for rows.Next() {
		var p PlayerPledge
		if err := rows.Scan(&p.CharacterID, &p.Slot, &p.PledgeID, &p.Locked); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) SetPledge(uid int64, charID, slot, pledgeID int) error {
	_, err := s.db.Exec(
		`INSERT INTO player_pledges (uid, character_id, slot, pledge_id, locked)
		 VALUES (?, ?, ?, ?, 0)
		 ON CONFLICT(uid, character_id, slot) DO UPDATE SET pledge_id=excluded.pledge_id`,
		uid, charID, slot, pledgeID)
	return err
}

func (s *Store) UnlockPledgeSlot(uid int64, charID, slot int) error {
	_, err := s.db.Exec(
		`INSERT OR IGNORE INTO player_pledges (uid, character_id, slot, pledge_id, locked)
		 VALUES (?, ?, ?, 0, 0)`, uid, charID, slot)
	return err
}

func (s *Store) LockPledge(uid int64, charID, slot, locked int) error {
	_, err := s.db.Exec(
		`UPDATE player_pledges SET locked=? WHERE uid=? AND character_id=? AND slot=?`,
		locked, uid, charID, slot)
	return err
}

func (s *Store) DeletePledge(uid int64, charID, slot int) error {
	_, err := s.db.Exec(
		`DELETE FROM player_pledges WHERE uid=? AND character_id=? AND slot=?`,
		uid, charID, slot)
	return err
}
