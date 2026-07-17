package pomelo

import (
	"encoding/json"

	"eternaltree-ps/config"
	"eternaltree-ps/pomelo/battle"
	"eternaltree-ps/store"
)

func RegisterRaidExtraHandlers(r *Router, st *store.Store, t *config.Tables) {
	r.Register(R_raid_relicRaid_createRelicRaid, handleCreateRaidWithType(st, t, "relic"))
	r.Register(R_raid_remainsRaid_createRemainsRaid, handleCreateRaidWithType(st, t, "remains"))
	r.Register(R_raid_towerRaid_createTowerRaid, handleCreateRaidWithType(st, t, "tower"))
	r.Register(R_raid_towerRaid_createKetherTowerRaid, handleCreateRaidWithType(st, t, "kether"))
	r.Register(R_raid_towerRaid_createSixTowerRaid, handleCreateRaidWithType(st, t, "six"))
	r.Register(R_raid_towerRaid_createWorldRaid, handleCreateRaidWithType(st, t, "world"))
	r.Register(R_raid_towerRaid_reliveTower, handleReliveTower(st))
	r.Register(R_raid_raidSupport_getRaidSupportList, handleGetRaidSupportList(st))
}

func handleCreateRaidWithType(st *store.Store, t *config.Tables, raidType string) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req raidCreateReq
		json.Unmarshal(ctx.Msg.Body, &req)
		req.RaidType = raidType
		party := buildPartyFromReq(req, st, ctx.UID)
		if len(party) == 0 {
			party = buildPartyFromDeck(st, ctx.UID)
		}
		stageID := int(req.StageID)
		if stageID == 0 {
			stageID = int(req.RaidID)
		}
		sess, err := battle.NewBattleSession(t, raidType, int(req.RaidID), stageID, party)
		if err != nil {
			return errResp(), nil
		}
		state, _ := sess.Serialize()
		st.SaveRaidSession(store.RaidSession{
			UID:      ctx.UID,
			RaidType: raidType,
			RaidID:   int(req.RaidID),
			Stage:    stageID,
			Turn:     0,
			State:    state,
		})
		ctx.Push("updateBattle", sess.Snapshot())
		return okResp(map[string]any{
			"raidType": raidType,
			"raidId":   uint(req.RaidID),
			"stageId":  uint(stageID),
			"battle":   sess.Snapshot(),
		}), nil
	}
}

func handleReliveTower(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		rs, _ := st.GetRaidSession(ctx.UID)
		if rs == nil {
			return errResp(), nil
		}
		sess, err := battle.DeserializeBattleSession(rs.State)
		if err != nil || sess == nil {
			return errResp(), nil
		}
		for i := range sess.Units {
			u := &sess.Units[i]
			if u.Side == 0 {
				u.HP = u.MaxHP
				u.Alive = true
				u.Buffs = nil
			}
		}
		state, _ := sess.Serialize()
		st.SaveRaidSession(store.RaidSession{
			UID: ctx.UID, RaidType: rs.RaidType, RaidID: rs.RaidID,
			Stage: rs.Stage, Turn: sess.Turn, State: state,
		})
		ctx.Push("updateBattle", sess.Snapshot())
		return okResp(map[string]any{"battle": sess.Snapshot()}), nil
	}
}

func handleGetRaidSupportList(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		summons, _ := st.GetSummons(ctx.UID)
		list := make([]map[string]any, 0, len(summons))
		for i, sm := range summons {
			if i >= 8 {
				break
			}
			list = append(list, map[string]any{
				"uniqueId":  sm.UniqueID,
				"summonId":  uint(sm.SummonID),
				"evolution": uint(sm.Evolution),
				"locked":    uint(sm.Locked),
			})
		}
		return okResp(map[string]any{"supportList": list}), nil
	}
}
