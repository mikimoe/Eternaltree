package pomelo

import (
	"encoding/json"
	"time"

	"eternaltree-ps/store"
)

const (
	relicKeyFloor       = "relic_floor"
	relicKeyBuffs       = "relic_buffs"
	relicKeyProgress    = "relic_progress"
	relicKeyWeekCleared = "relic_week_cleared"
	relicMaxFloor       = 12
)

func RegisterRelicHandlers(r *Router, st *store.Store) {
	r.Register(R_logic_relic_enterGroup, handleRelicEnterGroup(st))
	r.Register(R_logic_relic_enterRelic, handleRelicEnterRelic(st))
	r.Register(R_logic_relic_getRelic, handleRelicGetRelic(st))
	r.Register(R_logic_relic_getBuffList, handleRelicGetBuffList(st))
	r.Register(R_logic_relic_pickBuff, handleRelicPickBuff(st))
	r.Register(R_logic_relic_chooseWay, handleRelicChooseWay(st))
	r.Register(R_logic_relic_event, handleRelicEvent(st))
	r.Register(R_logic_relic_getReward, handleRelicGetReward(st))
	r.Register(R_logic_relic_weekReward, handleRelicWeekReward(st))
}

type relicEnterReq struct {
	GroupID uint `json:"groupId"`
}

func handleRelicEnterGroup(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req relicEnterReq
		json.Unmarshal(ctx.Msg.Body, &req)
		st.SetProgress(ctx.UID, relicKeyFloor, 1)
		st.SetProgress(ctx.UID, relicKeyBuffs, 0)
		st.SetProgress(ctx.UID, relicKeyProgress, 0)
		return okResp(map[string]any{
			"groupId":   req.GroupID,
			"floor":     uint(1),
			"maxFloor":  uint(relicMaxFloor),
			"startedAt": uint(time.Now().Unix()),
		}), nil
	}
}

type relicEnterNextReq struct {
	Floor uint `json:"floor"`
}

func handleRelicEnterRelic(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req relicEnterNextReq
		json.Unmarshal(ctx.Msg.Body, &req)
		floor, _ := st.GetProgress(ctx.UID, relicKeyFloor)
		if req.Floor > 0 {
			floor = int(req.Floor)
		}
		if floor < 1 {
			floor = 1
		}
		if floor > relicMaxFloor {
			floor = relicMaxFloor
		}
		st.SetProgress(ctx.UID, relicKeyFloor, floor)
		return okResp(map[string]any{
			"floor":    uint(floor),
			"maxFloor": uint(relicMaxFloor),
			"ways": []map[string]any{
				{"wayId": uint(1), "type": "battle"},
				{"wayId": uint(2), "type": "chest"},
				{"wayId": uint(3), "type": "buff"},
			},
		}), nil
	}
}

func handleRelicGetRelic(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		floor, _ := st.GetProgress(ctx.UID, relicKeyFloor)
		progress, _ := st.GetProgress(ctx.UID, relicKeyProgress)
		return okResp(map[string]any{
			"floor":    uint(floor),
			"progress": uint(progress),
			"maxFloor": uint(relicMaxFloor),
		}), nil
	}
}

func handleRelicGetBuffList(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		buffMask, _ := st.GetProgress(ctx.UID, relicKeyBuffs)
		buffs := []map[string]any{
			{"buffId": uint(1), "type": "atkUp", "value": uint(10), "name": "ATK +10%"},
			{"buffId": uint(2), "type": "defUp", "value": uint(10), "name": "DEF +10%"},
			{"buffId": uint(3), "type": "hpUp", "value": uint(20), "name": "HP +20%"},
		}
		return okResp(map[string]any{
			"buffMask": uint(buffMask),
			"buffs":    buffs,
		}), nil
	}
}

type relicPickBuffReq struct {
	BuffID uint `json:"buffId"`
}

func handleRelicPickBuff(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req relicPickBuffReq
		json.Unmarshal(ctx.Msg.Body, &req)
		if req.BuffID == 0 {
			return errResp(), nil
		}
		buffMask, _ := st.GetProgress(ctx.UID, relicKeyBuffs)
		buffMask |= 1 << (req.BuffID - 1)
		st.SetProgress(ctx.UID, relicKeyBuffs, buffMask)
		return okResp(map[string]any{
			"buffId":   req.BuffID,
			"buffMask": uint(buffMask),
		}), nil
	}
}

type relicChooseWayReq struct {
	WayID uint `json:"wayId"`
}

func handleRelicChooseWay(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req relicChooseWayReq
		json.Unmarshal(ctx.Msg.Body, &req)
		wayType := "battle"
		switch req.WayID {
		case 2:
			wayType = "chest"
		case 3:
			wayType = "buff"
		}
		return okResp(map[string]any{
			"wayId": req.WayID,
			"type":  wayType,
			"event": map[string]any{
				"type":   wayType,
				"floor":  uint(0),
				"reward": []any{},
			},
		}), nil
	}
}

type relicEventReq struct {
	EventID uint `json:"eventId"`
	Floor   uint `json:"floor"`
}

func handleRelicEvent(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req relicEventReq
		json.Unmarshal(ctx.Msg.Body, &req)
		progress, _ := st.GetProgress(ctx.UID, relicKeyProgress)
		progress++
		st.SetProgress(ctx.UID, relicKeyProgress, progress)
		floor, _ := st.GetProgress(ctx.UID, relicKeyFloor)
		var reward []any
		if req.EventID == 2 {
			newGold, _ := st.AddGold(ctx.UID, 500*floor)
			ctx.Push("updateGold", map[string]any{"gold": uint(newGold)})
			reward = []any{map[string]any{"type": "gold", "count": uint(500 * floor)}}
		}
		return okResp(map[string]any{
			"eventId":  req.EventID,
			"floor":    uint(floor),
			"progress": uint(progress),
			"reward":   reward,
		}), nil
	}
}

func handleRelicGetReward(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		floor, _ := st.GetProgress(ctx.UID, relicKeyFloor)
		if floor < relicMaxFloor {
			return errResp(), nil
		}
		goldReward := 10000
		newGold, _ := st.AddGold(ctx.UID, goldReward)
		ctx.Push("updateGold", map[string]any{"gold": uint(newGold)})
		itemID := 700201
		newCnt, _ := st.AddItem(ctx.UID, itemID, 5)
		ctx.Push("updateItem", map[string]any{"itemId": uint(itemID), "count": uint(newCnt)})
		weekCleared, _ := st.GetProgress(ctx.UID, relicKeyWeekCleared)
		st.SetProgress(ctx.UID, relicKeyWeekCleared, weekCleared+1)
		st.SetProgress(ctx.UID, relicKeyFloor, 0)
		return okResp(map[string]any{
			"gold":         uint(goldReward),
			"itemId":       uint(itemID),
			"itemCount":    uint(5),
			"floorCleared": uint(floor),
		}), nil
	}
}

func handleRelicWeekReward(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		weekCleared, _ := st.GetProgress(ctx.UID, relicKeyWeekCleared)
		if weekCleared == 0 {
			return errResp(), nil
		}
		goldReward := 2000 * weekCleared
		newGold, _ := st.AddGold(ctx.UID, goldReward)
		ctx.Push("updateGold", map[string]any{"gold": uint(newGold)})
		st.SetProgress(ctx.UID, relicKeyWeekCleared, 0)
		return okResp(map[string]any{
			"gold":        uint(goldReward),
			"weekCleared": uint(weekCleared),
		}), nil
	}
}
