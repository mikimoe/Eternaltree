package pomelo

import (
	"encoding/json"
	"log/slog"

	"eternaltree-ps/config"
	"eternaltree-ps/store"
)

func RegisterSummonHandlers(r *Router, st *store.Store, t *config.Tables) {
	r.Register(R_logic_summon_decomposeSummons, handleDecomposeSummons(st))
	r.Register(R_logic_summon_evolutionSummon, handleEvolutionSummon(st))
	r.Register(R_logic_summon_getSummonMap, handleGetSummonMap)
	r.Register(R_logic_summon_getSummonTalent, handleGetSummonTalent)
	r.Register(R_logic_summon_lockSummon, handleLockSummon(st))
	r.Register(R_logic_summon_sellSummons, handleSellSummons(st))
	r.Register(R_logic_summon_setSummonSupport, handleSetSummonSupport)
	r.Register(R_logic_summon_takeoffSummonSupport, handleTakeoffSummonSupport)
}

func handleDecomposeSummons(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			UniqueIDs []string `json:"uniqueIds"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		var gemGain int
		for _, id := range req.UniqueIDs {
			if err := st.DeleteSummon(ctx.UID, id); err != nil {
				slog.Warn("decompose summon", "id", id, "err", err)
				continue
			}
			gemGain += 10
		}
		if gemGain > 0 {
			newGem, _ := st.AddGem(ctx.UID, gemGain)
			ctx.Push("updateGem", map[string]any{"gem": uint(newGem)})
		}
		pushSummonListUpdate(ctx, st, ctx.UID)
		return emptyResp(), nil
	}
}

func handleEvolutionSummon(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			UniqueID string `json:"uniqueId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		summons, err := st.GetSummons(ctx.UID)
		if err != nil {
			return errResp(), nil
		}
		var curEvo int
		for _, s := range summons {
			if s.UniqueID == req.UniqueID {
				curEvo = s.Evolution
				break
			}
		}
		newEvo := curEvo + 1
		if newEvo > 5 {
			newEvo = 5
		}
		if err := st.UpdateSummonEvolution(ctx.UID, req.UniqueID, newEvo); err != nil {
			return errResp(), nil
		}
		pushSummonListUpdate(ctx, st, ctx.UID)
		return okResp(map[string]any{"evolution": uint(newEvo)}), nil
	}
}

func handleGetSummonMap(ctx *Context) (any, error) {
	return okResp(map[string]any{"summonMap": []any{}}), nil
}

func handleGetSummonTalent(ctx *Context) (any, error) {
	return okResp(map[string]any{"talents": []any{}}), nil
}

func handleLockSummon(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			UniqueID string `json:"uniqueId"`
			Locked   uint   `json:"locked"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		locked := 1
		if req.Locked == 0 {
			locked = 0
		}
		if err := st.UpdateSummonLock(ctx.UID, req.UniqueID, locked); err != nil {
			return errResp(), nil
		}
		pushSummonListUpdate(ctx, st, ctx.UID)
		return emptyResp(), nil
	}
}

func handleSellSummons(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			UniqueIDs []string `json:"uniqueIds"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		var goldGain int
		for _, id := range req.UniqueIDs {
			if err := st.DeleteSummon(ctx.UID, id); err != nil {
				continue
			}
			goldGain += 100
		}
		if goldGain > 0 {
			newGold, _ := st.AddGold(ctx.UID, goldGain)
			ctx.Push("updateGold", map[string]any{"gold": uint(newGold)})
		}
		pushSummonListUpdate(ctx, st, ctx.UID)
		return emptyResp(), nil
	}
}

func pushSummonListUpdate(ctx *Context, st *store.Store, uid int64) {
	summons, err := st.GetSummons(uid)
	if err != nil {
		slog.Warn("push summonList update", "err", err)
		return
	}
	list := make([]map[string]any, 0, len(summons))
	for _, s := range summons {
		list = append(list, map[string]any{
			"uniqueId":  s.UniqueID,
			"summonId":  uint(s.SummonID),
			"evolution": uint(s.Evolution),
			"locked":    uint(s.Locked),
			"getTime":   int(s.GetTime),
			"talent":    uint(s.Talent),
		})
	}
	ctx.Push("sendSummonList", map[string]any{"summons": list})
}

func handleSetSummonSupport(ctx *Context) (any, error) {
	return okResp(map[string]any{"supports": []any{}}), nil
}

func handleTakeoffSummonSupport(ctx *Context) (any, error) {
	return okResp(map[string]any{"supports": []any{}}), nil
}
