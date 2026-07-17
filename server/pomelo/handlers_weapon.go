package pomelo

import (
	"encoding/json"
	"log/slog"

	"eternaltree-ps/config"
	"eternaltree-ps/store"
)

func RegisterWeaponHandlers(r *Router, st *store.Store, t *config.Tables) {
	r.Register(R_logic_weapon_enhancementWeapon, handleEnhancementWeapon(st))
	r.Register(R_logic_weapon_evolutionWeapon, handleEvolutionWeapon(st))
	r.Register(R_logic_weapon_randomSlotsSkill, handleRandomSlotsSkill)
	r.Register(R_logic_weapon_updateSlotsSkill, handleUpdateSlotsSkill)
}

func handleEnhancementWeapon(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			UniqueID string `json:"uniqueId"`
			Exp      uint   `json:"exp"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		weapons, err := st.GetWeapons(ctx.UID)
		if err != nil {
			return errResp(), nil
		}
		var curLevel, curExp int
		for _, w := range weapons {
			if w.UniqueID == req.UniqueID {
				curLevel = w.Level
				curExp = w.Exp
				break
			}
		}
		totalExp := curExp + int(req.Exp)
		newLevel := curLevel + totalExp/100
		newExp := totalExp % 100
		if newLevel > 99 {
			newLevel = 99
		}
		if err := st.UpdateWeaponLevel(ctx.UID, req.UniqueID, newLevel, newExp); err != nil {
			return errResp(), nil
		}
		pushWeaponListUpdate(ctx, st, ctx.UID)
		return okResp(map[string]any{
			"level": uint(newLevel),
			"exp":   uint(newExp),
		}), nil
	}
}

func handleEvolutionWeapon(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			UniqueID string `json:"uniqueId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		weapons, err := st.GetWeapons(ctx.UID)
		if err != nil {
			return errResp(), nil
		}
		var curEvo int
		for _, w := range weapons {
			if w.UniqueID == req.UniqueID {
				curEvo = w.Evolution
				break
			}
		}
		newEvo := curEvo + 1
		if newEvo > 5 {
			newEvo = 5
		}
		if err := st.UpdateWeaponEvolution(ctx.UID, req.UniqueID, newEvo); err != nil {
			return errResp(), nil
		}
		pushWeaponListUpdate(ctx, st, ctx.UID)
		return okResp(map[string]any{"evolution": uint(newEvo)}), nil
	}
}

func pushWeaponListUpdate(ctx *Context, st *store.Store, uid int64) {
	weapons, err := st.GetWeapons(uid)
	if err != nil {
		slog.Warn("push weaponList update", "err", err)
		return
	}
	list := make([]map[string]any, 0, len(weapons))
	for _, w := range weapons {
		list = append(list, map[string]any{
			"uniqueId":   w.UniqueID,
			"weaponId":   uint(w.WeaponID),
			"level":      uint(w.Level),
			"exp":        uint(w.Exp),
			"evolution":  uint(w.Evolution),
			"skillLevel": uint(w.SkillLevel),
			"chips":      []any{},
			"getTime":    int(w.GetTime),
			"slots":      []any{},
		})
	}
	ctx.Push("sendWeaponList", map[string]any{"weapons": list})
}

func handleRandomSlotsSkill(ctx *Context) (any, error) {
	return okResp(map[string]any{"slots": []any{}}), nil
}

func handleUpdateSlotsSkill(ctx *Context) (any, error) {
	return emptyResp(), nil
}
