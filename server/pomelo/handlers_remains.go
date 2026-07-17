package pomelo

import (
	"encoding/json"

	"eternaltree-ps/store"
)

const (
	remainsKeyLayer       = "remains_layer"
	remainsKeyChests      = "remains_chests"
	remainsKeyBossWeaken  = "remains_boss_weakened"
	remainsKeyGroup       = "remains_group"
	remainsKeyBonusTaken  = "remains_bonus_taken"
	remainsMaxChests      = 5
	remainsMaxBossWeaken  = 3
)

func RegisterRemainsHandlers(r *Router, st *store.Store) {
	r.Register(R_logic_remains_selectRemainsGroup, handleRemainsSelectGroup(st))
	r.Register(R_logic_remains_queryRemainsGroup, handleRemainsQueryGroup(st))
	r.Register(R_logic_remains_queryRamainsPostion, handleRemainsQueryPosition(st))
	r.Register(R_logic_remains_queryRamainsAllPostion, handleRemainsQueryAllPosition(st))
	r.Register(R_logic_remains_selectParam, handleRemainsSelectParam(st))
	r.Register(R_logic_remains_getBonus, handleRemainsGetBonus(st))
	r.Register(R_logic_remains_queryBonus, handleRemainsQueryBonus(st))
	r.Register(R_logic_remains_openChest, handleRemainsOpenChest(st))
	r.Register(R_logic_remains_weakenBoss, handleRemainsWeakenBoss(st))
}

type remainsGroupReq struct {
	GroupID uint `json:"groupId"`
}

func handleRemainsSelectGroup(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req remainsGroupReq
		json.Unmarshal(ctx.Msg.Body, &req)
		if req.GroupID == 0 {
			req.GroupID = 1
		}
		st.SetProgress(ctx.UID, remainsKeyGroup, int(req.GroupID))
		st.SetProgress(ctx.UID, remainsKeyLayer, 1)
		st.SetProgress(ctx.UID, remainsKeyChests, 0)
		st.SetProgress(ctx.UID, remainsKeyBossWeaken, 0)
		st.SetProgress(ctx.UID, remainsKeyBonusTaken, 0)
		return okResp(map[string]any{
			"groupId":    req.GroupID,
			"layer":      uint(1),
			"chests":     uint(0),
			"maxChests":  uint(remainsMaxChests),
			"bossWeaken": uint(0),
		}), nil
	}
}

func handleRemainsQueryGroup(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		groupID, _ := st.GetProgress(ctx.UID, remainsKeyGroup)
		layer, _ := st.GetProgress(ctx.UID, remainsKeyLayer)
		if groupID == 0 {
			groupID = 1
			layer = 1
		}
		return okResp(map[string]any{
			"groupId": uint(groupID),
			"layer":   uint(layer),
			"groups": []map[string]any{
				{"groupId": uint(1), "name": "Ancient", "maxLayer": uint(10)},
				{"groupId": uint(2), "name": "Deep", "maxLayer": uint(15)},
				{"groupId": uint(3), "name": "Abyss", "maxLayer": uint(20)},
			},
		}), nil
	}
}

type remainsPositionReq struct {
	Layer uint `json:"layer"`
}

func handleRemainsQueryPosition(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req remainsPositionReq
		json.Unmarshal(ctx.Msg.Body, &req)
		layer, _ := st.GetProgress(ctx.UID, remainsKeyLayer)
		if req.Layer > 0 {
			layer = int(req.Layer)
		}
		chests, _ := st.GetProgress(ctx.UID, remainsKeyChests)
		bossWeaken, _ := st.GetProgress(ctx.UID, remainsKeyBossWeaken)
		return okResp(map[string]any{
			"layer":       uint(layer),
			"chests":      uint(chests),
			"maxChests":   uint(remainsMaxChests),
			"bossWeaken":  uint(bossWeaken),
			"maxWeaken":   uint(remainsMaxBossWeaken),
			"positions": []map[string]any{
				{"posId": uint(1), "type": "chest", "opened": chests >= 1},
				{"posId": uint(2), "type": "chest", "opened": chests >= 2},
				{"posId": uint(3), "type": "boss", "weakened": bossWeaken},
			},
		}), nil
	}
}

func handleRemainsQueryAllPosition(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		layer, _ := st.GetProgress(ctx.UID, remainsKeyLayer)
		chests, _ := st.GetProgress(ctx.UID, remainsKeyChests)
		bossWeaken, _ := st.GetProgress(ctx.UID, remainsKeyBossWeaken)
		positions := make([]map[string]any, 0, remainsMaxChests+1)
		for i := 1; i <= remainsMaxChests; i++ {
			positions = append(positions, map[string]any{
				"posId":  uint(i),
				"type":   "chest",
				"opened": chests >= i,
			})
		}
		positions = append(positions, map[string]any{
			"posId":    uint(remainsMaxChests + 1),
			"type":     "boss",
			"weakened": bossWeaken,
		})
		return okResp(map[string]any{
			"layer":     uint(layer),
			"positions": positions,
		}), nil
	}
}

type remainsParamReq struct {
	ParamID uint `json:"paramId"`
	Value   uint `json:"value"`
}

func handleRemainsSelectParam(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req remainsParamReq
		json.Unmarshal(ctx.Msg.Body, &req)
		return okResp(map[string]any{
			"paramId": req.ParamID,
			"value":   req.Value,
			"accepted": true,
		}), nil
	}
}

func handleRemainsQueryBonus(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		taken, _ := st.GetProgress(ctx.UID, remainsKeyBonusTaken)
		return okResp(map[string]any{
			"bonusTaken": uint(taken),
			"bonusList": []map[string]any{
				{"bonusId": uint(1), "type": "gold", "amount": uint(2000), "taken": taken >= 1},
				{"bonusId": uint(2), "type": "item", "itemId": uint(700301), "count": uint(3), "taken": taken >= 2},
			},
		}), nil
	}
}

func handleRemainsGetBonus(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		taken, _ := st.GetProgress(ctx.UID, remainsKeyBonusTaken)
		if taken >= 2 {
			return errResp(), nil
		}
		taken++
		st.SetProgress(ctx.UID, remainsKeyBonusTaken, taken)
		var reward map[string]any
		if taken == 1 {
			newGold, _ := st.AddGold(ctx.UID, 2000)
			ctx.Push("updateGold", map[string]any{"gold": uint(newGold)})
			reward = map[string]any{"type": "gold", "amount": uint(2000)}
		} else {
			itemID := 700301
			newCnt, _ := st.AddItem(ctx.UID, itemID, 3)
			ctx.Push("updateItem", map[string]any{"itemId": uint(itemID), "count": uint(newCnt)})
			reward = map[string]any{"type": "item", "itemId": uint(itemID), "count": uint(3)}
		}
		return okResp(map[string]any{
			"bonusId":   uint(taken),
			"reward":    reward,
			"bonusTaken": uint(taken),
		}), nil
	}
}

type remainsChestReq struct {
	PosID uint `json:"posId"`
}

func handleRemainsOpenChest(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req remainsChestReq
		json.Unmarshal(ctx.Msg.Body, &req)
		chests, _ := st.GetProgress(ctx.UID, remainsKeyChests)
		if chests >= remainsMaxChests {
			return errResp(), nil
		}
		chests++
		st.SetProgress(ctx.UID, remainsKeyChests, chests)
		layer, _ := st.GetProgress(ctx.UID, remainsKeyLayer)
		goldReward := 300 * layer
		newGold, _ := st.AddGold(ctx.UID, goldReward)
		ctx.Push("updateGold", map[string]any{"gold": uint(newGold)})
		itemID := 700301
		newCnt, _ := st.AddItem(ctx.UID, itemID, 1)
		ctx.Push("updateItem", map[string]any{"itemId": uint(itemID), "count": uint(newCnt)})
		return okResp(map[string]any{
			"posId":      req.PosID,
			"chests":     uint(chests),
			"maxChests":  uint(remainsMaxChests),
			"gold":       uint(goldReward),
			"itemId":     uint(itemID),
			"itemCount":  uint(1),
		}), nil
	}
}

func handleRemainsWeakenBoss(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		weaken, _ := st.GetProgress(ctx.UID, remainsKeyBossWeaken)
		if weaken >= remainsMaxBossWeaken {
			return errResp(), nil
		}
		weaken++
		st.SetProgress(ctx.UID, remainsKeyBossWeaken, weaken)
		layer, _ := st.GetProgress(ctx.UID, remainsKeyLayer)
		goldReward := 500 * layer * weaken
		newGold, _ := st.AddGold(ctx.UID, goldReward)
		ctx.Push("updateGold", map[string]any{"gold": uint(newGold)})
		if weaken == remainsMaxBossWeaken {
			layer++
			st.SetProgress(ctx.UID, remainsKeyLayer, layer)
			st.SetProgress(ctx.UID, remainsKeyChests, 0)
			st.SetProgress(ctx.UID, remainsKeyBossWeaken, 0)
			return okResp(map[string]any{
				"bossDefeated": true,
				"newLayer":     uint(layer),
				"gold":         uint(goldReward),
			}), nil
		}
		return okResp(map[string]any{
			"bossWeaken": uint(weaken),
			"maxWeaken":  uint(remainsMaxBossWeaken),
			"gold":       uint(goldReward),
		}), nil
	}
}
