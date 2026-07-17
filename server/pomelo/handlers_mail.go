package pomelo

import (
	"encoding/json"
	"log/slog"
	"strconv"
	"time"

	"eternaltree-ps/store"
)

func RegisterMailHandlers(r *Router, st *store.Store) {
	r.Register(R_mail_mail_getMailList, handleGetMailList(st))
	r.Register(R_mail_mail_recvMailAllAttach, handleRecvMailAllAttach(st))
	r.Register(R_mail_mail_recvMailAttach, handleRecvMailAttach(st))
	r.Register(R_mail_mailEx_getMailExList, handleGetMailExList(st))
	r.Register(R_mail_mailEx_hasNewMail, handleHasNewMail(st))
	r.Register(R_mail_mailEx_readMailEx, handleReadMailEx(st))
	r.Register(R_mail_mailEx_recvMailExAttach, handleRecvMailExAttach(st))
	r.Register(R_mail_mailEx_deleteMailEx, handleDeleteMailEx(st))
}

type mailAttachment struct {
	AttachID int `json:"attachId"`
	ConfigID int `json:"configId"`
	Num      int `json:"num"`
}

func parseAttachments(raw string) []mailAttachment {
	if raw == "" {
		return nil
	}
	var list []mailAttachment
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return nil
	}
	return list
}

func handleGetMailList(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		mails, err := st.GetMails(ctx.UID)
		if err != nil {
			slog.Warn("getMailList", "err", err)
			return okResp(map[string]any{"mails": []any{}}), nil
		}
		return okResp(map[string]any{"mails": buildMailList(mails)}), nil
	}
}

func handleGetMailExList(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		mails, err := st.GetMails(ctx.UID)
		if err != nil {
			slog.Warn("getMailExList", "err", err)
			return okResp(map[string]any{"mails": []any{}}), nil
		}
		return okResp(map[string]any{"mails": buildMailExList(mails)}), nil
	}
}

func handleHasNewMail(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		has, _ := st.HasNewMail(ctx.UID)
		return okResp(map[string]any{"hasNew": has}), nil
	}
}

func handleReadMailEx(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			MailID uint `json:"mailId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		st.ReadMail(ctx.UID, int64(req.MailID))
		return emptyResp(), nil
	}
}

func handleRecvMailAttach(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			MailID uint `json:"mailId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		attachments, err := st.GetMailAttachments(ctx.UID, int64(req.MailID))
		if err != nil {
			slog.Warn("recvMailAttach get", "err", err)
			return errResp(), nil
		}
		showRewards := grantMailAttachments(ctx, st, attachments)
		st.RecvMailAttach(ctx.UID, int64(req.MailID))
		return okResp(map[string]any{"showRewards": showRewards}), nil
	}
}

func handleRecvMailExAttach(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			MailID uint `json:"mailId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		attachments, err := st.GetMailAttachments(ctx.UID, int64(req.MailID))
		if err != nil {
			slog.Warn("recvMailExAttach get", "err", err)
			return errResp(), nil
		}
		showRewards := grantMailAttachments(ctx, st, attachments)
		st.RecvMailAttach(ctx.UID, int64(req.MailID))
		return okResp(map[string]any{"showRewards": showRewards}), nil
	}
}

func handleRecvMailAllAttach(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		mails, err := st.GetUnclaimedMails(ctx.UID)
		if err != nil {
			slog.Warn("recvMailAllAttach", "err", err)
			return errResp(), nil
		}
		combined := map[string]any{
			"gold": 0, "gem": 0, "cash": 0, "ap": 0, "bp": 0,
			"playerExp": 0, "professionExp": 0, "characterExp": 0,
			"items": []any{}, "characters": []any{}, "summons": []any{},
			"weapons": []any{}, "cores": []any{}, "skins": []any{},
			"icons": []any{}, "heads": []any{}, "titles": []any{},
		}
		for _, m := range mails {
			showRewards := grantMailAttachments(ctx, st, m.Attachments)
			mergeRewards(combined, showRewards)
		}
		st.RecvAllMailAttach(ctx.UID)
		return okResp(map[string]any{"showRewards": combined}), nil
	}
}

func handleDeleteMailEx(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			MailID uint `json:"mailId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		st.DeleteMail(ctx.UID, int64(req.MailID))
		return emptyResp(), nil
	}
}

func buildMailList(mails []store.PlayerMail) []any {
	list := make([]any, 0, len(mails))
	for _, m := range mails {
		atts := parseAttachments(m.Attachments)
		var att mailAttachment
		if len(atts) > 0 {
			att = atts[0]
		}
		list = append(list, map[string]any{
			"mailId":      strconv.FormatInt(m.MailID, 10),
			"sendTime":    int(m.SendTime),
			"attachId":    uint(att.AttachID),
			"configId":    uint(att.ConfigID),
			"num":         uint(att.Num),
			"isReceived":  uint(m.RecvFlag),
			"receivedTime": 0,
			"isLimitTime": uint(0),
			"limitTime":   0,
			"opCode":      uint(m.Type),
			"title":       m.Title,
			"context":     m.Content,
		})
	}
	return list
}

func buildMailExList(mails []store.PlayerMail) []any {
	list := make([]any, 0, len(mails))
	for _, m := range mails {
		atts := parseAttachments(m.Attachments)
		attachList := make([]any, 0, len(atts))
		for _, a := range atts {
			attachList = append(attachList, map[string]any{
				"attachId": uint(a.AttachID),
				"configId": uint(a.ConfigID),
				"num":      uint(a.Num),
			})
		}
		list = append(list, map[string]any{
			"mailId":      uint(m.MailID),
			"sendTime":    int(m.SendTime),
			"attachList":  attachList,
			"needReceive": uint(m.RecvFlag),
			"receivedTime": 0,
			"isLimitTime": uint(0),
			"limitTime":   0,
			"isReaded":    uint(m.ReadFlag),
			"opCode":      uint(m.Type),
			"title":       m.Title,
			"context":     m.Content,
		})
	}
	return list
}

const (
	attachWeapon    = 1
	attachCore      = 2
	attachSummon    = 3
	attachSkin      = 5
	attachGold      = 6
	attachGem       = 7
	attachCharacter = 10
	attachItem      = 11
	attachHeadFrame = 12
	attachHeadIcon  = 13
	attachCash      = 14
	attachMonthCard = 15
	attachTitle     = 21
)

func grantMailAttachments(ctx *Context, st *store.Store, attachmentsJSON string) map[string]any {
	rewards := newEmptyRewards()
	atts := parseAttachments(attachmentsJSON)
	for _, a := range atts {
		switch a.AttachID {
		case attachGold:
			newGold, err := st.AddGold(ctx.UID, a.Num)
			if err != nil {
				slog.Warn("mail grant gold", "err", err)
				continue
			}
			rewards["gold"] = uint(newGold)
			ctx.Push("updateGold", map[string]any{"gold": uint(newGold)})
		case attachGem:
			newGem, err := st.AddGem(ctx.UID, a.Num)
			if err != nil {
				slog.Warn("mail grant gem", "err", err)
				continue
			}
			rewards["gem"] = uint(newGem)
			ctx.Push("updateGem", map[string]any{"gem": uint(newGem)})
		case attachItem:
			newCnt, err := st.AddItem(ctx.UID, a.ConfigID, a.Num)
			if err != nil {
				slog.Warn("mail grant item", "err", err)
				continue
			}
			items := rewards["items"].([]any)
			rewards["items"] = append(items, map[string]any{"id": uint(a.ConfigID), "count": uint(a.Num)})
			ctx.Push("updateItem", map[string]any{"itemId": uint(a.ConfigID), "count": uint(newCnt)})
		case attachCharacter:
			err := st.UpsertCharacter(ctx.UID, a.ConfigID, nil)
			if err != nil {
				slog.Warn("mail grant character", "err", err)
				continue
			}
			chars := rewards["characters"].([]any)
			rewards["characters"] = append(chars, map[string]any{"id": uint(a.ConfigID), "count": uint(a.Num)})
		case attachSummon:
			_, err := st.UpsertSummon(ctx.UID, a.ConfigID)
			if err != nil {
				slog.Warn("mail grant summon", "err", err)
				continue
			}
			summons := rewards["summons"].([]any)
			rewards["summons"] = append(summons, map[string]any{"id": uint(a.ConfigID), "count": uint(a.Num)})
		case attachWeapon:
			uid := "wp_" + strconv.FormatInt(time.Now().UnixNano(), 16)
			err := st.UpsertWeapon(ctx.UID, uid, a.ConfigID)
			if err != nil {
				slog.Warn("mail grant weapon", "err", err)
				continue
			}
			weapons := rewards["weapons"].([]any)
			rewards["weapons"] = append(weapons, map[string]any{"id": uint(a.ConfigID), "count": uint(a.Num)})
		case attachCore:
			_, err := st.AddCore(ctx.UID, a.ConfigID)
			if err != nil {
				slog.Warn("mail grant core", "err", err)
				continue
			}
			cores := rewards["cores"].([]any)
			rewards["cores"] = append(cores, map[string]any{"id": uint(a.ConfigID), "count": uint(a.Num)})
		case attachSkin:
			skins := rewards["skins"].([]any)
			rewards["skins"] = append(skins, uint(a.ConfigID))
		case attachHeadFrame:
			heads := rewards["heads"].([]any)
			rewards["heads"] = append(heads, uint(a.ConfigID))
		case attachHeadIcon:
			icons := rewards["icons"].([]any)
			rewards["icons"] = append(icons, uint(a.ConfigID))
		case attachTitle:
			titles := rewards["titles"].([]any)
			rewards["titles"] = append(titles, uint(a.ConfigID))
		case attachCash:
			rewards["cash"] = uint(a.Num)
		default:
			slog.Warn("mail grant unknown attach", "attachId", a.AttachID)
		}
	}
	return rewards
}

func newEmptyRewards() map[string]any {
	return map[string]any{
		"gold": 0, "gem": 0, "cash": 0, "ap": 0, "bp": 0,
		"playerExp": 0, "professionExp": 0, "characterExp": 0,
		"items": []any{}, "characters": []any{}, "summons": []any{},
		"weapons": []any{}, "cores": []any{}, "skins": []any{},
		"icons": []any{}, "heads": []any{}, "titles": []any{},
	}
}

func mergeRewards(dst, src map[string]any) {
	for k, v := range src {
		switch val := v.(type) {
		case uint:
			if cur, ok := dst[k].(uint); ok {
				dst[k] = cur + val
			}
		case []any:
			if cur, ok := dst[k].([]any); ok {
				dst[k] = append(cur, val...)
			}
		}
	}
}
