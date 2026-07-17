package pomelo

import (
	"encoding/json"
	"log/slog"
	"strconv"

	"eternaltree-ps/config"
	"eternaltree-ps/pomelo/battle"
	"eternaltree-ps/store"
)

func RegisterRaidHandlers(r *Router, st *store.Store, t *config.Tables) {
	r.Register(R_raid_raid_createRaid, handleCreateRaid(st, t))
	r.Register(R_raid_raid_stageInitialAction, handleStageInitialAction(st))
	r.Register(R_raid_raid_normalAttack, handleRaidAction(st, t, "normal"))
	r.Register(R_raid_raid_useSkill, handleRaidAction(st, t, "skill"))
	r.Register(R_raid_raid_useBurst, handleRaidAction(st, t, "burst"))
	r.Register(R_raid_raid_useLBSkill, handleRaidAction(st, t, "lb"))
	r.Register(R_raid_raid_useRaidItem, handleUseRaidItem(st))
	r.Register(R_raid_raid_callSummon, handleCallSummon(st))
	r.Register(R_raid_raid_quickBattle, handleQuickBattle(st, t))
	r.Register(R_raid_raid_retreat, handleRetreat(st))
	r.Register(R_raid_raid_directReward, handleDirectReward(st, t))
	r.Register(R_raid_raid_getCurrentSingleRaid, handleGetCurrentRaid(st))
}

type raidCreateReq struct {
	RaidID   uint        `json:"raidId"`
	StageID  uint        `json:"stageId"`
	Party    []partyChar `json:"party"`
	DeckID   uint        `json:"deckId"`
	RaidType string      `json:"raidType"`
}

type partyChar struct {
	CharID   uint `json:"charId"`
	Level    uint `json:"level"`
	SkinID   uint `json:"skinId"`
	WeaponID uint `json:"weaponId"`
}

func handleCreateRaid(st *store.Store, t *config.Tables) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req raidCreateReq
		json.Unmarshal(ctx.Msg.Body, &req)
		raidType := req.RaidType
		if raidType == "" {
			raidType = "normal"
		}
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
			slog.Error("createRaid new session", "uid", ctx.UID, "err", err)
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

func buildPartyFromReq(req raidCreateReq, st *store.Store, uid int64) []battle.PartyMember {
	out := make([]battle.PartyMember, 0, len(req.Party))
	for _, c := range req.Party {
		lvl := int(c.Level)
		if lvl < 1 {
			lvl = 1
		}
		out = append(out, battle.PartyMember{
			CharID:   int(c.CharID),
			Level:    lvl,
			SkinID:   int(c.SkinID),
			WeaponID: int(c.WeaponID),
		})
	}
	return out
}

func buildPartyFromDeck(st *store.Store, uid int64) []battle.PartyMember {
	role, err := st.GetPlayerRole(uid)
	if err != nil || role == nil {
		return nil
	}
	chars, err := st.GetCharacters(uid)
	if err != nil || len(chars) == 0 {
		return nil
	}
	out := make([]battle.PartyMember, 0, len(chars))
	for _, c := range chars {
		out = append(out, battle.PartyMember{
			CharID: c.CharacterID,
			Level:  c.Level,
			SkinID: c.SkinID,
		})
		if len(out) >= 4 {
			break
		}
	}
	return out
}

func handleStageInitialAction(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		rs, _ := st.GetRaidSession(ctx.UID)
		if rs == nil {
			return emptyResp(), nil
		}
		sess, err := battle.DeserializeBattleSession(rs.State)
		if err != nil || sess == nil {
			return emptyResp(), nil
		}
		return okResp(map[string]any{"battle": sess.Snapshot()}), nil
	}
}

type raidActionReq struct {
	SrcIdx  int  `json:"srcIdx"`
	TgtIdx  int  `json:"tgtIdx"`
	SkillID uint `json:"skillId"`
}

func handleRaidAction(st *store.Store, t *config.Tables, kind string) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req raidActionReq
		json.Unmarshal(ctx.Msg.Body, &req)
		rs, _ := st.GetRaidSession(ctx.UID)
		if rs == nil {
			return errResp(), nil
		}
		sess, err := battle.DeserializeBattleSession(rs.State)
		if err != nil || sess == nil {
			return errResp(), nil
		}
		var events []battle.BattleEvent
		switch kind {
		case "normal":
			events = sess.NormalAttack(req.SrcIdx, req.TgtIdx)
		case "skill":
			events = sess.UseSkill(req.SrcIdx, req.TgtIdx, int(req.SkillID))
		case "burst":
			events = sess.UseBurst(req.SrcIdx, req.TgtIdx)
		case "lb":
			events = sess.UseLBSkill(req.SrcIdx, req.TgtIdx)
		}
		if events == nil {
			return errResp(), nil
		}
		won := sess.CheckWin()
		lost := sess.CheckLose()
		if won || lost {
			sess.State = "won"
			if lost {
				sess.State = "lost"
			}
			state, _ := sess.Serialize()
			st.SaveRaidSession(store.RaidSession{
				UID:      ctx.UID,
				RaidType: rs.RaidType,
				RaidID:   rs.RaidID,
				Stage:    rs.Stage,
				Turn:     sess.Turn,
				State:    state,
			})
			if won {
				grantRaidRewards(ctx, st, t, rs)
				st.DeleteRaidSession(ctx.UID)
				ctx.Push("raidResult", map[string]any{
					"result":   "win",
					"raidType": rs.RaidType,
					"raidId":   uint(rs.RaidID),
					"stageId":  uint(rs.Stage),
				})
			} else {
				ctx.Push("raidResult", map[string]any{
					"result":   "lose",
					"raidType": rs.RaidType,
					"raidId":   uint(rs.RaidID),
					"stageId":  uint(rs.Stage),
				})
			}
			return okResp(map[string]any{
				"battle": sess.Snapshot(),
				"events": events,
				"result": sess.State,
			}), nil
		}
		state, _ := sess.Serialize()
		st.SaveRaidSession(store.RaidSession{
			UID:      ctx.UID,
			RaidType: rs.RaidType,
			RaidID:   rs.RaidID,
			Stage:    rs.Stage,
			Turn:     sess.Turn,
			State:    state,
		})
		ctx.Push("updateBattle", sess.Snapshot())
		return okResp(map[string]any{
			"battle": sess.Snapshot(),
			"events": events,
		}), nil
	}
}

type raidItemReq struct {
	ItemID uint `json:"itemId"`
	TgtIdx int  `json:"tgtIdx"`
}

func handleUseRaidItem(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req raidItemReq
		json.Unmarshal(ctx.Msg.Body, &req)
		rs, _ := st.GetRaidSession(ctx.UID)
		if rs == nil {
			return errResp(), nil
		}
		sess, err := battle.DeserializeBattleSession(rs.State)
		if err != nil || sess == nil {
			return errResp(), nil
		}
		events := sess.UseRaidItem(int(req.ItemID), req.TgtIdx)
		state, _ := sess.Serialize()
		st.SaveRaidSession(store.RaidSession{
			UID: ctx.UID, RaidType: rs.RaidType, RaidID: rs.RaidID,
			Stage: rs.Stage, Turn: sess.Turn, State: state,
		})
		ctx.Push("updateBattle", sess.Snapshot())
		return okResp(map[string]any{"battle": sess.Snapshot(), "events": events}), nil
	}
}

type summonReq struct {
	SummonID uint `json:"summonId"`
	SrcIdx   int  `json:"srcIdx"`
	TgtIdx   int  `json:"tgtIdx"`
}

func handleCallSummon(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req summonReq
		json.Unmarshal(ctx.Msg.Body, &req)
		rs, _ := st.GetRaidSession(ctx.UID)
		if rs == nil {
			return errResp(), nil
		}
		sess, err := battle.DeserializeBattleSession(rs.State)
		if err != nil || sess == nil {
			return errResp(), nil
		}
		events := sess.CallSummon(req.SrcIdx, req.TgtIdx, int(req.SummonID))
		state, _ := sess.Serialize()
		st.SaveRaidSession(store.RaidSession{
			UID: ctx.UID, RaidType: rs.RaidType, RaidID: rs.RaidID,
			Stage: rs.Stage, Turn: sess.Turn, State: state,
		})
		ctx.Push("updateBattle", sess.Snapshot())
		return okResp(map[string]any{"battle": sess.Snapshot(), "events": events}), nil
	}
}

func handleQuickBattle(st *store.Store, t *config.Tables) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req raidCreateReq
		json.Unmarshal(ctx.Msg.Body, &req)
		stageID := int(req.StageID)
		if stageID == 0 {
			stageID = int(req.RaidID)
		}
		key := "qb_" + strconv.Itoa(stageID)
		cnt, _ := st.GetProgress(ctx.UID, key)
		if cnt >= 99 {
			return errResp(), nil
		}
		st.SetProgress(ctx.UID, key, cnt+1)
		grantRaidRewards(ctx, st, t, &store.RaidSession{
			UID: ctx.UID, RaidType: "quick", RaidID: int(req.RaidID), Stage: stageID,
		})
		return okResp(map[string]any{
			"raidId":  uint(req.RaidID),
			"stageId": uint(stageID),
			"result":  "win",
		}), nil
	}
}

func handleRetreat(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		rs, _ := st.GetRaidSession(ctx.UID)
		if rs != nil {
			sess, _ := battle.DeserializeBattleSession(rs.State)
			if sess != nil {
				sess.Retreat()
			}
			st.DeleteRaidSession(ctx.UID)
		}
		return emptyResp(), nil
	}
}

func handleDirectReward(st *store.Store, t *config.Tables) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req raidCreateReq
		json.Unmarshal(ctx.Msg.Body, &req)
		stageID := int(req.StageID)
		if stageID == 0 {
			stageID = int(req.RaidID)
		}
		clearKey := "clear_" + strconv.Itoa(stageID)
		cleared, _ := st.GetProgress(ctx.UID, clearKey)
		if cleared == 0 {
			return errResp(), nil
		}
		grantRaidRewards(ctx, st, t, &store.RaidSession{
			UID: ctx.UID, RaidType: "sweep", RaidID: int(req.RaidID), Stage: stageID,
		})
		return okResp(map[string]any{
			"raidId":  uint(req.RaidID),
			"stageId": uint(stageID),
			"result":  "win",
		}), nil
	}
}

func handleGetCurrentRaid(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		rs, _ := st.GetRaidSession(ctx.UID)
		if rs == nil {
			return okResp(map[string]any{"raid": nil}), nil
		}
		sess, err := battle.DeserializeBattleSession(rs.State)
		if err != nil || sess == nil {
			return okResp(map[string]any{"raid": nil}), nil
		}
		return okResp(map[string]any{
			"raid": map[string]any{
				"raidType": rs.RaidType,
				"raidId":   uint(rs.RaidID),
				"stageId":  uint(rs.Stage),
				"turn":     uint(sess.Turn),
				"battle":   sess.Snapshot(),
			},
		}), nil
	}
}

func grantRaidRewards(ctx *Context, st *store.Store, t *config.Tables, rs *store.RaidSession) {
	sc := battle.LoadStageConfig(t, rs.Stage)
	gold := 500
	exp := 100
	if sc != nil {
		if sc.ExpReward > 0 {
			exp = sc.ExpReward
		}
		gold = 200 + sc.Difficulty*100
	}
	newGold, _ := st.AddGold(ctx.UID, gold)
	ctx.Push("updateGold", map[string]any{"gold": uint(newGold)})

	itemID := 700101
	newCnt, _ := st.AddItem(ctx.UID, itemID, 1)
	ctx.Push("updateItem", map[string]any{
		"itemId": uint(itemID),
		"count":  uint(newCnt),
	})

	clearKey := "clear_" + strconv.Itoa(rs.Stage)
	prev, _ := st.GetProgress(ctx.UID, clearKey)
	if prev == 0 {
		st.SetProgress(ctx.UID, clearKey, 1)
	}
	_ = exp
}
