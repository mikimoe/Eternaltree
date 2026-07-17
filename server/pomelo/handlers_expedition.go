package pomelo

import (
	"encoding/json"
	"time"

	"eternaltree-ps/store"
)

const expeditionDuration = int64(4 * 3600)

func RegisterExpeditionHandlers(r *Router, st *store.Store) {
	r.Register(R_logic_expedition_getExpeditionList, handleGetExpeditionList(st))
	r.Register(R_logic_expedition_upExpedition, handleUpExpedition(st))
	r.Register(R_logic_expedition_stopExpedition, handleStopExpedition(st))
	r.Register(R_logic_expedition_getExpeditionReward, handleGetExpeditionReward(st))
}

func handleGetExpeditionList(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		active, _ := st.GetExpeditions(ctx.UID)
		now := time.Now().Unix()
		list := make([]map[string]any, 0, len(active))
		for _, e := range active {
			list = append(list, map[string]any{
				"expeditionId": uint(e.ExpeditionID),
				"startTime":    uint(e.StartTime),
				"endTime":      uint(e.EndTime),
				"charIds":      toUintSlice(e.CharIDs),
				"finished":     e.EndTime <= now,
			})
		}
		available := []map[string]any{
			{"expeditionId": uint(1), "name": "Forest", "duration": uint(expeditionDuration)},
			{"expeditionId": uint(2), "name": "Ruins", "duration": uint(expeditionDuration * 2)},
			{"expeditionId": uint(3), "name": "Abyss", "duration": uint(expeditionDuration * 4)},
		}
		return okResp(map[string]any{
			"active":    list,
			"available": available,
		}), nil
	}
}

type expeditionReq struct {
	ExpeditionID uint  `json:"expeditionId"`
	CharIDs      []uint `json:"charIds"`
}

func handleUpExpedition(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req expeditionReq
		json.Unmarshal(ctx.Msg.Body, &req)
		if req.ExpeditionID == 0 {
			return errResp(), nil
		}
		now := time.Now().Unix()
		duration := expeditionDuration
		if req.ExpeditionID == 2 {
			duration = expeditionDuration * 2
		} else if req.ExpeditionID == 3 {
			duration = expeditionDuration * 4
		}
		ids := make([]int, 0, len(req.CharIDs))
		for _, c := range req.CharIDs {
			ids = append(ids, int(c))
		}
		e := store.PlayerExpedition{
			ExpeditionID: int(req.ExpeditionID),
			StartTime:    now,
			EndTime:      now + duration,
			CharIDs:      ids,
		}
		if err := st.UpsertExpedition(ctx.UID, e); err != nil {
			return errResp(), nil
		}
		return okResp(map[string]any{
			"expeditionId": uint(req.ExpeditionID),
			"startTime":    uint(now),
			"endTime":      uint(now + duration),
		}), nil
	}
}

type expeditionIDReq struct {
	ExpeditionID uint `json:"expeditionId"`
}

func handleStopExpedition(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req expeditionIDReq
		json.Unmarshal(ctx.Msg.Body, &req)
		if err := st.DeleteExpedition(ctx.UID, int(req.ExpeditionID)); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleGetExpeditionReward(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req expeditionIDReq
		json.Unmarshal(ctx.Msg.Body, &req)
		active, _ := st.GetExpeditions(ctx.UID)
		var target *store.PlayerExpedition
		for i := range active {
			if active[i].ExpeditionID == int(req.ExpeditionID) {
				target = &active[i]
				break
			}
		}
		if target == nil {
			return errResp(), nil
		}
		now := time.Now().Unix()
		if target.EndTime > now {
			return errResp(), nil
		}
		goldReward := 500 * int(req.ExpeditionID)
		newGold, _ := st.AddGold(ctx.UID, goldReward)
		ctx.Push("updateGold", map[string]any{"gold": uint(newGold)})
		itemID := 700101 + int(req.ExpeditionID)
		newCnt, _ := st.AddItem(ctx.UID, itemID, 2)
		ctx.Push("updateItem", map[string]any{"itemId": uint(itemID), "count": uint(newCnt)})
		st.DeleteExpedition(ctx.UID, int(req.ExpeditionID))
		return okResp(map[string]any{
			"expeditionId": uint(req.ExpeditionID),
			"gold":         uint(goldReward),
			"itemId":       uint(itemID),
			"itemCount":    uint(2),
		}), nil
	}
}

func toUintSlice(in []int) []uint {
	out := make([]uint, 0, len(in))
	for _, v := range in {
		out = append(out, uint(v))
	}
	return out
}
