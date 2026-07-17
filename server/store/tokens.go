package store

import (
	"database/sql"
	"time"
)

type Token struct {
	AccessToken string
	UID         int64
	Account     string
	ExpireTime  int64
	AccessKey   string
}

func (s *Store) SetToken(t Token) error {
	_, err := s.db.Exec(
		`INSERT OR REPLACE INTO tokens (access_token, uid, account, expire_time, access_key)
		 VALUES (?,?,?,?,?)`,
		t.AccessToken, t.UID, t.Account, t.ExpireTime, t.AccessKey,
	)
	return err
}

func (s *Store) GetToken(accessToken string) (*Token, error) {
	t := &Token{}
	err := s.db.QueryRow(
		`SELECT access_token, uid, account, expire_time, access_key
		 FROM tokens WHERE access_token = ? AND expire_time > ?`,
		accessToken, time.Now().Unix(),
	).Scan(&t.AccessToken, &t.UID, &t.Account, &t.ExpireTime, &t.AccessKey)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return t, err
}

func (s *Store) SetAccessKey(accessToken, accessKey string) error {
	_, err := s.db.Exec(
		`UPDATE tokens SET access_key = ? WHERE access_token = ?`,
		accessKey, accessToken,
	)
	return err
}

func (s *Store) RemoveToken(accessToken string) error {
	_, err := s.db.Exec(`DELETE FROM tokens WHERE access_token = ?`, accessToken)
	return err
}

type Code struct {
	CodeToken  string
	Account    string
	Op         int
	Code       string
	ExpireTime int64
}

func (s *Store) SetCode(c Code) error {
	_, err := s.db.Exec(
		`INSERT OR REPLACE INTO codes (code_token, account, op, code, expire_time)
		 VALUES (?,?,?,?,?)`,
		c.CodeToken, c.Account, c.Op, c.Code, c.ExpireTime,
	)
	return err
}

func (s *Store) GetCode(codeToken string) (*Code, error) {
	c := &Code{}
	err := s.db.QueryRow(
		`SELECT code_token, account, op, code, expire_time
		 FROM codes WHERE code_token = ? AND expire_time > ?`,
		codeToken, time.Now().Unix(),
	).Scan(&c.CodeToken, &c.Account, &c.Op, &c.Code, &c.ExpireTime)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return c, err
}

func (s *Store) RemoveCode(codeToken string) error {
	_, err := s.db.Exec(`DELETE FROM codes WHERE code_token = ?`, codeToken)
	return err
}
