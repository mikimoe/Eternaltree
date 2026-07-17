package pomelo

import (
	"encoding/json"
	"log/slog"
	"math/rand"

	"eternaltree-ps/config"
	"eternaltree-ps/store"
)

func RegisterMiscHandlers(r *Router, st *store.Store, t *config.Tables) {
	r.Register(R_logic_ad_getAdList, handleGetAdList)
	r.Register(R_logic_profession_setProfessionSkin, handleSetProfessionSkin)
	r.Register(R_logic_profession_unlockMaster, handleUnlockMaster)
	r.Register(R_logic_profession_unlockProfession, handleUnlockProfession)
	r.Register(R_logic_eventBox_drawEventBoxWithWeight, handleDrawEventBoxWithWeight(st, t))
	r.Register(R_logic_dmmPay_dmmReciboPay, handleDmmReciboPay)
	r.Register(R_logic_tower_rank, handleTowerRank(st))
}

func handleGetAdList(ctx *Context) (any, error) {
	return okResp(map[string]any{"adList": []any{}}), nil
}

func handleTowerRank(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		rank, err := st.GetPlayerRank(100)
		if err != nil {
			slog.Warn("towerRank", "err", err)
			return okResp(map[string]any{"rankList": []any{}}), nil
		}
		list := make([]any, 0, len(rank))
		for i, e := range rank {
			list = append(list, map[string]any{
				"rank":     uint(i + 1),
				"uid":      uint(e.UID),
				"roleName": e.RoleName,
				"exp":      uint(e.Exp),
				"iconId":   uint(e.IconID),
				"headId":   uint(e.HeadID),
			})
		}
		return okResp(map[string]any{"rankList": list}), nil
	}
}

func handleDrawEventBoxWithWeight(st *store.Store, t *config.Tables) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			BoxID   uint `json:"boxId"`
			BoxNum  uint `json:"boxNum"`
			DrawCnt uint `json:"drawCnt"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if req.DrawCnt == 0 {
			req.DrawCnt = 1
		}
		entry := t.GetEntry("EventBox", uintToStr(req.BoxID))
		if entry == nil {
			slog.Warn("drawEventBox config not found", "boxId", req.BoxID)
			return okResp(map[string]any{"progressList": []any{}}), nil
		}
		outPutList, _ := entry["7"].([]any)
		if len(outPutList) == 0 {
			return okResp(map[string]any{"progressList": []any{}}), nil
		}
		combined := newEmptyRewards()
		for i := uint(0); i < req.DrawCnt; i++ {
			picked := pickWeightedOutput(outPutList)
			if picked == nil {
				continue
			}
			att := mailAttachment{
				AttachID: tableInt(picked, "2"),
				ConfigID: tableInt(picked, "3"),
				Num:      tableInt(picked, "4"),
			}
			if att.Num == 0 {
				att.Num = 1
			}
			rewards := grantMailAttachments(ctx, st, mustJSON([]mailAttachment{att}))
			mergeRewards(combined, rewards)
		}
		if hasRewards(combined) {
			ctx.Push("notifyPayReward", map[string]any{"showRewards": combined})
		}
		return okResp(map[string]any{"progressList": []any{}}), nil
	}
}

func pickWeightedOutput(list []any) map[string]any {
	var totalWeight int
	for _, e := range list {
		em, ok := e.(map[string]any)
		if !ok {
			continue
		}
		w := tableInt(em, "5")
		if w <= 0 {
			w = 1
		}
		totalWeight += w
	}
	if totalWeight == 0 {
		return nil
	}
	r := rand.Intn(totalWeight)
	var acc int
	for _, e := range list {
		em, ok := e.(map[string]any)
		if !ok {
			continue
		}
		w := tableInt(em, "5")
		if w <= 0 {
			w = 1
		}
		acc += w
		if r < acc {
			return em
		}
	}
	return nil
}

func hasRewards(r map[string]any) bool {
	if v, ok := r["gold"].(uint); ok && v > 0 {
		return true
	}
	if v, ok := r["gem"].(uint); ok && v > 0 {
		return true
	}
	for _, key := range []string{"items", "characters", "summons", "weapons", "cores", "skins", "icons", "heads", "titles"} {
		if v, ok := r[key].([]any); ok && len(v) > 0 {
			return true
		}
	}
	return false
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func uintToStr(u uint) string {
	if u == 0 {
		return ""
	}
	return jsonInt(u)
}

func handleSetProfessionSkin(ctx *Context) (any, error) {
	return emptyResp(), nil
}

func handleUnlockMaster(ctx *Context) (any, error) {
	return emptyResp(), nil
}

func handleUnlockProfession(ctx *Context) (any, error) {
	return emptyResp(), nil
}

func handleDmmReciboPay(ctx *Context) (any, error) {
	return emptyResp(), nil
}
