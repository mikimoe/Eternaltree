package store

import (
	"database/sql"
	"fmt"
	"regexp"
	"time"
)

type User struct {
	ID           int64  `json:"id"`
	Account      string `json:"account"`
	Password     string `json:"-"`
	Mobile       string `json:"mobile"`
	Mail         string `json:"mail"`
	Nickname     string `json:"nickname"`
	IsRealName   int    `json:"isRealName"`
	Birthday     string `json:"birthday"`
	Buid         string `json:"buid"`
	IsBindBuid   int    `json:"isBindBuid"`
	IsBindMobile int    `json:"isBindMobile"`
	IsBindMail   int    `json:"isBindMail"`
	IsBindPsw    int    `json:"isBindPsw"`
}

var phoneRe = regexp.MustCompile(`^\d{11}$`)
var emailRe = regexp.MustCompile(`^\w+([-+.']\w+)*@\w+([-.]\w+)*\.\w+([-.]\w+)*$`)

func isPhone(s string) bool  { return phoneRe.MatchString(s) }
func isEmail(s string) bool  { return emailRe.MatchString(s) }

func (s *Store) CreateUser(account, password string) (*User, error) {
	u := &User{
		Account:      account,
		Password:     password,
		Mobile:       "",
		Mail:         "",
		Nickname:     fmt.Sprintf("Player%d", time.Now().UnixNano()%100000),
		IsBindMobile: 0,
		IsBindMail:   0,
		IsBindPsw:    0,
	}
	if isPhone(account) {
		u.Mobile = account
		u.IsBindMobile = 1
	}
	if isEmail(account) {
		u.Mail = account
		u.IsBindMail = 1
	}
	if password != "" {
		u.IsBindPsw = 1
	}
	res, err := s.db.Exec(
		`INSERT INTO users (account, password, mobile, mail, nickname, is_bind_mobile, is_bind_mail, is_bind_psw, create_time)
		 VALUES (?,?,?,?,?,?,?,?,?)`,
		u.Account, u.Password, u.Mobile, u.Mail, u.Nickname,
		u.IsBindMobile, u.IsBindMail, u.IsBindPsw, time.Now().Unix(),
	)
	if err != nil {
		return nil, err
	}
	u.ID, _ = res.LastInsertId()
	return u, nil
}

func (s *Store) FindUser(account string) (*User, error) {
	u := &User{}
	err := s.db.QueryRow(
		`SELECT id, account, password, mobile, mail, nickname, is_real_name, birthday, buid,
		        is_bind_buid, is_bind_mobile, is_bind_mail, is_bind_psw
		 FROM users WHERE account = ?`, account,
	).Scan(&u.ID, &u.Account, &u.Password, &u.Mobile, &u.Mail, &u.Nickname,
		&u.IsRealName, &u.Birthday, &u.Buid,
		&u.IsBindBuid, &u.IsBindMobile, &u.IsBindMail, &u.IsBindPsw)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return u, err
}

func (s *Store) FindUserByID(id int64) (*User, error) {
	u := &User{}
	err := s.db.QueryRow(
		`SELECT id, account, password, mobile, mail, nickname, is_real_name, birthday, buid,
		        is_bind_buid, is_bind_mobile, is_bind_mail, is_bind_psw
		 FROM users WHERE id = ?`, id,
	).Scan(&u.ID, &u.Account, &u.Password, &u.Mobile, &u.Mail, &u.Nickname,
		&u.IsRealName, &u.Birthday, &u.Buid,
		&u.IsBindBuid, &u.IsBindMobile, &u.IsBindMail, &u.IsBindPsw)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return u, err
}

func (s *Store) FindOrCreateUser(account string) (*User, error) {
	u, err := s.FindUser(account)
	if err != nil {
		return nil, err
	}
	if u != nil {
		return u, nil
	}
	return s.CreateUser(account, "")
}

func (s *Store) UpdateUser(account string, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	set := ""
	args := []any{}
	for k, v := range fields {
		if set != "" {
			set += ", "
		}
		set += k + " = ?"
		args = append(args, v)
	}
	args = append(args, account)
	_, err := s.db.Exec(`UPDATE users SET `+set+` WHERE account = ?`, args...)
	return err
}

func (s *Store) DeleteUser(account string) error {
	_, err := s.db.Exec(`DELETE FROM users WHERE account = ?`, account)
	return err
}
