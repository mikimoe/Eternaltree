package pomelo

import (
	"encoding/json"
	"log/slog"

	"eternaltree-ps/store"
)

func RegisterDeckHandlers(r *Router, st *store.Store) {
	r.Register(R_logic_deck_resetDeck, handleResetDeck(st))
	r.Register(R_logic_deck_uploadBaseDeck, handleUploadDeck(st))
	r.Register(R_logic_deck_uploadDeck, handleUploadDeck(st))
	r.Register(R_logic_deck_uploadDeckCharacter, handleUploadDeckCharacter(st))
	r.Register(R_logic_deck_uploadDeckCore, handleUploadDeckCore(st))
	r.Register(R_logic_deck_uploadDeckCoreEx, handleUploadDeckCore(st))
	r.Register(R_logic_deck_uploadDeckLeader, handleUploadDeckLeader(st))
	r.Register(R_logic_deck_uploadDeckSummon, handleUploadDeckSummon(st))
	r.Register(R_logic_deck_uploadTalent, handleUploadTalent(st))
}

func handleResetDeck(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			DeckID uint `json:"deckId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		d := store.PlayerDeck{
			DeckID:       int(req.DeckID),
			MainWeapon:   "",
			Comment:      "",
			FormationID:  2200001,
			CharacterIDs: []int{},
			SkillIDs:     []int{},
			CoreSlots:    []any{},
			SummonSlots:  []any{},
		}
		if err := st.UpsertDeck(ctx.UID, d); err != nil {
			return errResp(), nil
		}
		pushDeckListUpdate(ctx, st, ctx.UID)
		return emptyResp(), nil
	}
}

func handleUploadDeck(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req store.PlayerDeck
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if req.DeckID == 0 {
			return errResp(), nil
		}
		if req.CharacterIDs == nil {
			req.CharacterIDs = []int{}
		}
		if req.SkillIDs == nil {
			req.SkillIDs = []int{}
		}
		if req.CoreSlots == nil {
			req.CoreSlots = []any{}
		}
		if req.SummonSlots == nil {
			req.SummonSlots = []any{}
		}
		if req.FormationID == 0 {
			req.FormationID = 2200001
		}
		if err := st.UpsertDeck(ctx.UID, req); err != nil {
			return errResp(), nil
		}
		pushDeckListUpdate(ctx, st, ctx.UID)
		return emptyResp(), nil
	}
}

func handleUploadDeckCharacter(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			DeckID       uint  `json:"deckId"`
			CharacterIDs []int `json:"characters"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		decks, err := st.GetDecks(ctx.UID)
		if err != nil {
			return errResp(), nil
		}
		for _, d := range decks {
			if d.DeckID == int(req.DeckID) {
				d.CharacterIDs = req.CharacterIDs
				if err := st.UpsertDeck(ctx.UID, d); err != nil {
					return errResp(), nil
				}
				pushDeckListUpdate(ctx, st, ctx.UID)
				return emptyResp(), nil
			}
		}
		return errResp(), nil
	}
}

func handleUploadTalent(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			DeckID   uint `json:"deckId"`
			TalentID uint `json:"talentId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		decks, err := st.GetDecks(ctx.UID)
		if err != nil {
			return errResp(), nil
		}
		for _, d := range decks {
			if d.DeckID == int(req.DeckID) {
				d.TalentID = int(req.TalentID)
				if err := st.UpsertDeck(ctx.UID, d); err != nil {
					return errResp(), nil
				}
				pushDeckListUpdate(ctx, st, ctx.UID)
				return emptyResp(), nil
			}
		}
		return errResp(), nil
	}
}

func pushDeckListUpdate(ctx *Context, st *store.Store, uid int64) {
	decks, err := st.GetDecks(uid)
	if err != nil {
		slog.Warn("push deckList update", "err", err)
		return
	}
	list := make([]map[string]any, 0, len(decks))
	for _, d := range decks {
		chars := make([]uint, 0, len(d.CharacterIDs))
		for _, c := range d.CharacterIDs {
			chars = append(chars, uint(c))
		}
		skills := make([]uint, 0, len(d.SkillIDs))
		for _, s := range d.SkillIDs {
			skills = append(skills, uint(s))
		}
		list = append(list, map[string]any{
			"deckId":      uint(d.DeckID),
			"mainWeapon":  d.MainWeapon,
			"comment":     d.Comment,
			"skills":      skills,
			"characters":  chars,
			"cores":       []any{},
			"summons":     []any{},
			"formationId": uint(d.FormationID),
			"talentId":    uint(d.TalentID),
			"element":     uint(d.Element),
		})
	}
	ctx.Push("sendDeckList", map[string]any{"decks": list})
}

func handleUploadDeckCore(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			DeckID uint  `json:"deckId"`
			Cores  []any `json:"cores"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		decks, err := st.GetDecks(ctx.UID)
		if err != nil {
			return errResp(), nil
		}
		for _, d := range decks {
			if d.DeckID == int(req.DeckID) {
				d.CoreSlots = req.Cores
				if err := st.UpsertDeck(ctx.UID, d); err != nil {
					return errResp(), nil
				}
				pushDeckListUpdate(ctx, st, ctx.UID)
				return emptyResp(), nil
			}
		}
		return errResp(), nil
	}
}

func handleUploadDeckLeader(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			DeckID     uint   `json:"deckId"`
			MainWeapon string `json:"mainWeapon"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		decks, err := st.GetDecks(ctx.UID)
		if err != nil {
			return errResp(), nil
		}
		for _, d := range decks {
			if d.DeckID == int(req.DeckID) {
				d.MainWeapon = req.MainWeapon
				if err := st.UpsertDeck(ctx.UID, d); err != nil {
					return errResp(), nil
				}
				pushDeckListUpdate(ctx, st, ctx.UID)
				return emptyResp(), nil
			}
		}
		return errResp(), nil
	}
}

func handleUploadDeckSummon(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			DeckID  uint  `json:"deckId"`
			Summons []any `json:"summons"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		decks, err := st.GetDecks(ctx.UID)
		if err != nil {
			return errResp(), nil
		}
		for _, d := range decks {
			if d.DeckID == int(req.DeckID) {
				d.SummonSlots = req.Summons
				if err := st.UpsertDeck(ctx.UID, d); err != nil {
					return errResp(), nil
				}
				pushDeckListUpdate(ctx, st, ctx.UID)
				return emptyResp(), nil
			}
		}
		return errResp(), nil
	}
}
