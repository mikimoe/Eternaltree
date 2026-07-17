package pomelo

import (
	"encoding/json"
	"log/slog"

	"eternaltree-ps/config"
	"eternaltree-ps/store"
)

func RegisterCoreHandlers(r *Router, st *store.Store, t *config.Tables) {
	r.Register(R_logic_core_changeCoreTalent, handleChangeCoreTalent(st))
	r.Register(R_logic_core_decomposeCores, handleDecomposeCores(st))
	r.Register(R_logic_core_enhancementCore, handleEnhancementCore(st))
	r.Register(R_logic_core_enhancementCoreSkill, handleEnhancementCoreSkill(st))
	r.Register(R_logic_core_evolutionCore, handleEvolutionCore(st))
	r.Register(R_logic_core_getCoreMap, handleGetCoreMap)
	r.Register(R_logic_core_lockCore, handleLockCore(st))
	r.Register(R_logic_core_sellCores, handleSellCores(st))
	r.Register(R_logic_core_ultCore, handleUltCore(st))
	r.Register(R_logic_core_upCoreBonus, handleUpCoreBonus(st))
	r.Register(R_logic_core_upCoreTalent, handleUpCoreTalent(st))
}

func handleGetCoreMap(ctx *Context) (any, error) {
	return okResp(map[string]any{"coreMap": []any{}}), nil
}

func handleChangeCoreTalent(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			UniqueID string `json:"uniqueId"`
			Talent   uint   `json:"talent"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if err := st.UpdateCore(ctx.UID, req.UniqueID, map[string]any{"talent": req.Talent}); err != nil {
			return errResp(), nil
		}
		pushCoreListUpdate(ctx, st, ctx.UID)
		return emptyResp(), nil
	}
}

func handleDecomposeCores(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			UniqueIDs []string `json:"uniqueIds"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		for _, uid := range req.UniqueIDs {
			if err := st.DeleteCore(ctx.UID, uid); err != nil {
				slog.Warn("decomposeCore", "uid", ctx.UID, "core", uid, "err", err)
			}
		}
		pushCoreListUpdate(ctx, st, ctx.UID)
		return okResp(map[string]any{"rewards": []any{}}), nil
	}
}

func handleEnhancementCore(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			UniqueID string `json:"uniqueId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		c, err := st.GetCore(ctx.UID, req.UniqueID)
		if err != nil || c == nil {
			return errResp(), nil
		}
		newLevel := c.Level + 1
		if err := st.UpdateCore(ctx.UID, req.UniqueID, map[string]any{"level": newLevel}); err != nil {
			return errResp(), nil
		}
		pushCoreListUpdate(ctx, st, ctx.UID)
		return okResp(map[string]any{"level": uint(newLevel)}), nil
	}
}

func handleEnhancementCoreSkill(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		return emptyResp(), nil
	}
}

func handleEvolutionCore(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			UniqueID string `json:"uniqueId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		c, err := st.GetCore(ctx.UID, req.UniqueID)
		if err != nil || c == nil {
			return errResp(), nil
		}
		newEvo := c.Evolution + 1
		if newEvo > 3 {
			newEvo = 3
		}
		if err := st.UpdateCore(ctx.UID, req.UniqueID, map[string]any{"evolution": newEvo}); err != nil {
			return errResp(), nil
		}
		pushCoreListUpdate(ctx, st, ctx.UID)
		return okResp(map[string]any{"evolution": uint(newEvo)}), nil
	}
}

func handleLockCore(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			UniqueID string `json:"uniqueId"`
			Locked   uint   `json:"locked"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if err := st.LockCore(ctx.UID, req.UniqueID, int(req.Locked)); err != nil {
			return errResp(), nil
		}
		pushCoreListUpdate(ctx, st, ctx.UID)
		return emptyResp(), nil
	}
}

func handleSellCores(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			UniqueIDs []string `json:"uniqueIds"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		var goldGain int
		for _, uid := range req.UniqueIDs {
			c, _ := st.GetCore(ctx.UID, uid)
			if c != nil {
				goldGain += 100
			}
			if err := st.DeleteCore(ctx.UID, uid); err != nil {
				slog.Warn("sellCore", "uid", ctx.UID, "core", uid, "err", err)
			}
		}
		if goldGain > 0 {
			newGold, _ := st.AddGold(ctx.UID, goldGain)
			ctx.Push("updateGold", map[string]any{"gold": uint(newGold)})
		}
		pushCoreListUpdate(ctx, st, ctx.UID)
		return emptyResp(), nil
	}
}

func handleUltCore(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			UniqueID string `json:"uniqueId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if err := st.UpdateCore(ctx.UID, req.UniqueID, map[string]any{"evolution": 4}); err != nil {
			return errResp(), nil
		}
		pushCoreListUpdate(ctx, st, ctx.UID)
		return emptyResp(), nil
	}
}

func handleUpCoreBonus(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		return emptyResp(), nil
	}
}

func handleUpCoreTalent(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			UniqueID string `json:"uniqueId"`
			Talent   uint   `json:"talent"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if err := st.UpdateCore(ctx.UID, req.UniqueID, map[string]any{"talent": req.Talent}); err != nil {
			return errResp(), nil
		}
		pushCoreListUpdate(ctx, st, ctx.UID)
		return emptyResp(), nil
	}
}

func pushCoreListUpdate(ctx *Context, st *store.Store, uid int64) {
	cores, err := st.GetCores(uid)
	if err != nil {
		slog.Warn("push coreList update", "err", err)
		return
	}
	list := make([]map[string]any, 0, len(cores))
	for _, c := range cores {
		list = append(list, map[string]any{
			"uniqueId":  c.UniqueID,
			"coreId":    uint(c.CoreID),
			"level":     uint(c.Level),
			"exp":       uint(c.Exp),
			"evolution": uint(c.Evolution),
			"talent":    uint(c.Talent),
			"locked":    uint(c.Locked),
			"getTime":   int(c.GetTime),
		})
	}
	ctx.Push("sendCoreList", map[string]any{"cores": list})
}
