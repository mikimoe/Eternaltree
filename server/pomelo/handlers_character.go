package pomelo

import (
	"encoding/json"
	"log/slog"

	"eternaltree-ps/config"
	"eternaltree-ps/store"
)

func RegisterCharacterHandlers(r *Router, st *store.Store, t *config.Tables) {
	r.Register(R_logic_character_setCharacterSkin, handleSetCharacterSkin(st))
	r.Register(R_logic_character_upStageCharacter, handleUpStageCharacter(st, t))
	r.Register(R_logic_character_enhancementCharacter, handleEnhancementCharacter(st, t))
	r.Register(R_logic_character_evolutionCharacter, handleEvolutionCharacter(st, t))
	r.Register(R_logic_character_increaseTrust, handleIncreaseTrust(st))
	r.Register(R_logic_character_getTrustReward, handleGetTrustReward)
	r.Register(R_logic_character_getCharacterTalent, handleGetCharacterTalent)
	r.Register(R_logic_character_upCharacterTalent, handleUpCharacterTalent)
	r.Register(R_logic_character_openPledgeSlot, handleOpenPledgeSlot)
	r.Register(R_logic_character_lockSlotPledge, handleLockSlotPledge(st))
	r.Register(R_logic_character_unlockSlotPledge, handleUnlockSlotPledge)
	r.Register(R_logic_character_pledgeCharacter, handlePledgeCharacter(st))
	r.Register(R_logic_character_randomPledge, handleRandomPledge(st))
	r.Register(R_logic_character_savePledge, handleSavePledge(st))
	r.Register(R_logic_character_choosePledge, handleChoosePledge(st))
	r.Register(R_logic_character_recycleStageItem, handleRecycleStageItem)
	r.Register(R_logic_character_upSpCharPa, handleUpSpCharPa(st))
	r.Register(R_logic_character_enhancementSpCharTalent, handleEnhancementSpCharTalent(st))
	r.Register(R_logic_character_unlockSpCharTalent, handleUnlockSpCharTalent(st))
	r.Register(R_logic_character_setSpCharTalentEnable, handleSetSpCharTalentEnable(st))
}

func handleSetCharacterSkin(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			CharacterID uint `json:"characterId"`
			SkinID      uint `json:"skinId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if err := st.UpdateCharacterSkin(ctx.UID, int(req.CharacterID), int(req.SkinID)); err != nil {
			return errResp(), nil
		}
		pushCharacterListUpdate(ctx, st, ctx.UID)
		return emptyResp(), nil
	}
}

func handleUpStageCharacter(st *store.Store, t *config.Tables) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			CharacterID uint `json:"characterId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		chars, err := st.GetCharacters(ctx.UID)
		if err != nil {
			return errResp(), nil
		}
		var curStage int
		for _, c := range chars {
			if c.CharacterID == int(req.CharacterID) {
				curStage = c.Stage
				break
			}
		}
		newStage := curStage + 1
		if err := st.UpdateCharacterStage(ctx.UID, int(req.CharacterID), newStage); err != nil {
			return errResp(), nil
		}
		pushCharacterListUpdate(ctx, st, ctx.UID)
		return okResp(map[string]any{"stage": uint(newStage)}), nil
	}
}

func handleEnhancementCharacter(st *store.Store, t *config.Tables) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			CharacterID uint `json:"characterId"`
			Exp         uint `json:"exp"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		chars, err := st.GetCharacters(ctx.UID)
		if err != nil {
			return errResp(), nil
		}
		var curLevel, curExp int
		for _, c := range chars {
			if c.CharacterID == int(req.CharacterID) {
				curLevel = c.Level
				curExp = c.Exp
				break
			}
		}
		totalExp := curExp + int(req.Exp)
		newLevel := characterLevelFromExp(t, totalExp)
		if newLevel < curLevel {
			newLevel = curLevel
		}
		if err := st.UpdateCharacterLevel(ctx.UID, int(req.CharacterID), newLevel, totalExp); err != nil {
			return errResp(), nil
		}
		pushCharacterListUpdate(ctx, st, ctx.UID)
		return okResp(map[string]any{
			"level": uint(newLevel),
			"exp":   uint(totalExp),
		}), nil
	}
}

func handleEvolutionCharacter(st *store.Store, t *config.Tables) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			CharacterID uint `json:"characterId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		chars, err := st.GetCharacters(ctx.UID)
		if err != nil {
			return errResp(), nil
		}
		var curEvo int
		for _, c := range chars {
			if c.CharacterID == int(req.CharacterID) {
				curEvo = c.Evolution
				break
			}
		}
		newEvo := curEvo + 1
		if newEvo > 3 {
			newEvo = 3
		}
		if err := st.UpdateCharacterEvolution(ctx.UID, int(req.CharacterID), newEvo); err != nil {
			return errResp(), nil
		}
		pushCharacterListUpdate(ctx, st, ctx.UID)
		return okResp(map[string]any{"evolution": uint(newEvo)}), nil
	}
}

func handleIncreaseTrust(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			CharacterID uint `json:"characterId"`
			Trust       uint `json:"trust"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		chars, err := st.GetCharacters(ctx.UID)
		if err != nil {
			return errResp(), nil
		}
		var curTrust, curTrustLevel int
		for _, c := range chars {
			if c.CharacterID == int(req.CharacterID) {
				curTrust = c.Trust
				curTrustLevel = c.TrustLevel
				break
			}
		}
		newTrust := curTrust + int(req.Trust)
		newLevel := curTrustLevel
		if newTrust >= 100 {
			newLevel++
			newTrust -= 100
		}
		if err := st.UpdateCharacterTrust(ctx.UID, int(req.CharacterID), newTrust, newLevel); err != nil {
			return errResp(), nil
		}
		pushCharacterListUpdate(ctx, st, ctx.UID)
		return okResp(map[string]any{
			"trust":      uint(newTrust),
			"trustLevel": uint(newLevel),
		}), nil
	}
}

func handleGetTrustReward(ctx *Context) (any, error) {
	return okResp(map[string]any{"rewards": []any{}}), nil
}

func handleGetCharacterTalent(ctx *Context) (any, error) {
	return okResp(map[string]any{"talents": []any{}}), nil
}

func characterLevelFromExp(t *config.Tables, exp int) int {
	if exp <= 0 {
		return 1
	}
	level := 1
	for i := 1; i <= 100; i++ {
		need := i * 100
		if exp < need {
			break
		}
		exp -= need
		level++
	}
	return level
}

func pushCharacterListUpdate(ctx *Context, st *store.Store, uid int64) {
	chars, err := st.GetCharacters(uid)
	if err != nil {
		slog.Warn("push characterList update", "err", err)
		return
	}
	list := make([]map[string]any, 0, len(chars))
	for _, c := range chars {
		list = append(list, map[string]any{
			"characterId": uint(c.CharacterID),
			"level":       uint(c.Level),
			"exp":         uint(c.Exp),
			"evolution":   uint(c.Evolution),
			"getTime":     int(c.GetTime),
			"skinId":      uint(c.SkinID),
			"stage":       uint(c.Stage),
			"trustLevel":  uint(c.TrustLevel),
			"trust":       uint(c.Trust),
			"rewardLevel": uint(c.RewardLevel),
		})
	}
	ctx.Push("sendCharacterList", map[string]any{"characters": list})
}

func handleUpCharacterTalent(ctx *Context) (any, error) {
	return okResp(map[string]any{"talents": []any{}}), nil
}

func handleOpenPledgeSlot(ctx *Context) (any, error) {
	return okResp(map[string]any{"pledges": []any{}}), nil
}

func handleLockSlotPledge(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			CharacterID uint `json:"characterId"`
			Slot        uint `json:"slot"`
			Locked      uint `json:"locked"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if err := st.LockPledge(ctx.UID, int(req.CharacterID), int(req.Slot), int(req.Locked)); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleUnlockSlotPledge(ctx *Context) (any, error) {
	return emptyResp(), nil
}

func handlePledgeCharacter(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			CharacterID uint `json:"characterId"`
			Slot        uint `json:"slot"`
			PledgeID    uint `json:"pledgeId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if err := st.SetPledge(ctx.UID, int(req.CharacterID), int(req.Slot), int(req.PledgeID)); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleRandomPledge(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		return okResp(map[string]any{"pledges": []any{}}), nil
	}
}

func handleSavePledge(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			CharacterID uint `json:"characterId"`
			Slot        uint `json:"slot"`
			PledgeID    uint `json:"pledgeId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if err := st.SetPledge(ctx.UID, int(req.CharacterID), int(req.Slot), int(req.PledgeID)); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleChoosePledge(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			CharacterID uint `json:"characterId"`
			Slot        uint `json:"slot"`
			PledgeID    uint `json:"pledgeId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if err := st.SetPledge(ctx.UID, int(req.CharacterID), int(req.Slot), int(req.PledgeID)); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleRecycleStageItem(ctx *Context) (any, error) {
	return emptyResp(), nil
}

func handleUpSpCharPa(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		return okResp(map[string]any{"spCharPas": []any{}}), nil
	}
}

func handleEnhancementSpCharTalent(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		return okResp(map[string]any{"spCharTalents": []any{}}), nil
	}
}

func handleUnlockSpCharTalent(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		return okResp(map[string]any{"spCharTalents": []any{}}), nil
	}
}

func handleSetSpCharTalentEnable(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		return emptyResp(), nil
	}
}
