package pomelo

import (
	"encoding/json"
	"log/slog"

	"eternaltree-ps/config"
	"eternaltree-ps/pomelo/battle"
	"eternaltree-ps/store"
)

func RegisterMultiRaidHandlers(r *Router, st *store.Store, t *config.Tables) {
	mgr := globalMultiRaidManager

	r.Register(R_multiRaid_multiRaid_createMultiRaid, handleCreateMultiRaid(mgr))
	r.Register(R_multiRaid_multiRaid_createMultiRaidDirect, handleCreateMultiRaid(mgr))
	r.Register(R_multiRaid_multiRaid_createRoom, handleCreateMultiRaid(mgr))
	r.Register(R_multiRaid_multiRaid_createTeamRaid, handleCreateMultiRaid(mgr, true))
	r.Register(R_multiRaid_multiRaid_createTeamRoom, handleCreateMultiRaid(mgr, true))

	r.Register(R_multiRaid_multiRaid_joinMultiRaid, handleJoinMultiRaid(mgr))
	r.Register(R_multiRaid_multiRaid_joinMultiRaidDirect, handleJoinMultiRaid(mgr))
	r.Register(R_multiRaid_multiRaid_joinRoom, handleJoinMultiRaid(mgr))
	r.Register(R_multiRaid_multiRaid_joinTeamRaid, handleJoinMultiRaid(mgr))
	r.Register(R_multiRaid_multiRaid_joinTeamRoom, handleJoinMultiRaid(mgr))

	r.Register(R_multiRaid_multiRaid_leaveRoom, handleLeaveMultiRaid(mgr))
	r.Register(R_multiRaid_multiRaid_leaveTeamRoom, handleLeaveMultiRaid(mgr))
	r.Register(R_multiRaid_multiRaid_dismissRoom, handleDismissRoom(mgr))

	r.Register(R_multiRaid_multiRaid_handoverOwner, handleTransferOwner(mgr))
	r.Register(R_multiRaid_multiRaid_transferOwner, handleTransferOwner(mgr))
	r.Register(R_multiRaid_multiRaid_kickPlayer, handleKickPlayer(mgr))
	r.Register(R_multiRaid_multiRaid_kickTeamPlayer, handleKickPlayer(mgr))

	r.Register(R_multiRaid_multiRaid_setReady, handleSetReady(mgr))
	r.Register(R_multiRaid_multiRaid_setTeamReady, handleSetReady(mgr))
	r.Register(R_multiRaid_multiRaid_setTeamRoomReady, handleSetReady(mgr))
	r.Register(R_multiRaid_multiRaid_setStatus, handleSetStatus(mgr))
	r.Register(R_multiRaid_multiRaid_setTeamMemberPos, handleSetMemberPos(mgr))

	r.Register(R_multiRaid_multiRaid_roomSetting, handleRoomSetting(mgr))
	r.Register(R_multiRaid_multiRaid_shareRoom, handleShareRoom(mgr))
	r.Register(R_multiRaid_multiRaid_shareTeam, handleShareRoom(mgr))

	r.Register(R_multiRaid_multiRaid_queryRoom, handleQueryRoom(mgr))
	r.Register(R_multiRaid_multiRaid_queryTeamRooms, handleQueryTeamRooms(mgr))
	r.Register(R_multiRaid_multiRaid_getCurrentRoom, handleGetCurrentRoom(mgr))
	r.Register(R_multiRaid_multiRaid_getCurrentTeam, handleGetCurrentRoom(mgr))
	r.Register(R_multiRaid_multiRaid_getCurrentRoomRaid, handleGetCurrentRoom(mgr))
	r.Register(R_multiRaid_multiRaid_getCurrentRaidDirect, handleGetCurrentRoom(mgr))
	r.Register(R_multiRaid_multiRaid_getPlayerRaidList, handleGetPlayerRaidList(mgr))
	r.Register(R_multiRaid_multiRaid_searchRoomGlobal, handleSearchRoomGlobal(mgr))

	r.Register(R_multiRaid_multiRaid_multiCallSummon, handleMultiCallSummon(mgr))
	r.Register(R_multiRaid_multiRaid_multiNormalAttack, handleMultiBattleAction(mgr, "normal"))
	r.Register(R_multiRaid_multiRaid_multiRetreat, handleMultiRetreat(mgr))
	r.Register(R_multiRaid_multiRaid_multiStageInitialAction, handleMultiStageInitialAction(mgr, st, t))
	r.Register(R_multiRaid_multiRaid_multiUseBurst, handleMultiBattleAction(mgr, "burst"))
	r.Register(R_multiRaid_multiRaid_multiUseLBSkill, handleMultiBattleAction(mgr, "lb"))
	r.Register(R_multiRaid_multiRaid_multiUseRaidItem, handleMultiUseRaidItem(mgr))
	r.Register(R_multiRaid_multiRaid_multiUseSkill, handleMultiBattleAction(mgr, "skill"))

	r.Register(R_multiRaid_multiRaid_sendRaidEmoji, handleMultiEmoji(mgr, "recvRaidEmoji"))
	r.Register(R_multiRaid_multiRaid_sendRoomEmoji, handleMultiEmoji(mgr, "recvRoomEmoji"))
	r.Register(R_multiRaid_multiRaid_sendTeamEmoji, handleMultiEmoji(mgr, "recvTeamEmoji"))
}

func handleCreateMultiRaid(mgr *MultiRaidManager, teamMode ...bool) HandlerFunc {
	tm := len(teamMode) > 0 && teamMode[0]
	return func(ctx *Context) (any, error) {
		var req struct {
			RaidID uint `json:"raidId"`
		}
		if len(ctx.Msg.Body) > 0 {
			_ = json.Unmarshal(ctx.Msg.Body, &req)
		}
		room, err := mgr.CreateRoom(ctx.UID, int(req.RaidID), tm)
		if err != nil {
			slog.Warn("multiRaid create", "uid", ctx.UID, "err", err)
			return errResp(), nil
		}
		return okResp(map[string]any{"room": roomToMap(room)}), nil
	}
}

func handleJoinMultiRaid(mgr *MultiRaidManager) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			RoomID string `json:"roomId"`
		}
		if len(ctx.Msg.Body) > 0 {
			_ = json.Unmarshal(ctx.Msg.Body, &req)
		}
		room, err := mgr.JoinRoom(req.RoomID, ctx.UID)
		if err != nil {
			slog.Warn("multiRaid join", "uid", ctx.UID, "room", req.RoomID, "err", err)
			return errResp(), nil
		}
		return okResp(map[string]any{"room": roomToMap(room)}), nil
	}
}

func handleLeaveMultiRaid(mgr *MultiRaidManager) HandlerFunc {
	return func(ctx *Context) (any, error) {
		if err := mgr.LeaveRoom(ctx.UID); err != nil {
			slog.Warn("multiRaid leave", "uid", ctx.UID, "err", err)
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleDismissRoom(mgr *MultiRaidManager) HandlerFunc {
	return func(ctx *Context) (any, error) {
		if err := mgr.DismissByOwner(ctx.UID); err != nil {
			slog.Warn("multiRaid dismiss", "uid", ctx.UID, "err", err)
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleTransferOwner(mgr *MultiRaidManager) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			TargetUID uint `json:"targetUid"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if err := mgr.TransferOwner(ctx.UID, int64(req.TargetUID)); err != nil {
			slog.Warn("multiRaid transfer", "uid", ctx.UID, "target", req.TargetUID, "err", err)
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleKickPlayer(mgr *MultiRaidManager) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			TargetUID uint `json:"targetUid"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if err := mgr.KickPlayer(ctx.UID, int64(req.TargetUID)); err != nil {
			slog.Warn("multiRaid kick", "uid", ctx.UID, "target", req.TargetUID, "err", err)
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleSetReady(mgr *MultiRaidManager) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			Ready bool `json:"ready"`
		}
		if len(ctx.Msg.Body) > 0 {
			_ = json.Unmarshal(ctx.Msg.Body, &req)
		}
		if err := mgr.SetReady(ctx.UID, req.Ready); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleSetStatus(mgr *MultiRaidManager) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			Status uint `json:"status"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if err := mgr.SetStatus(ctx.UID, int(req.Status)); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleSetMemberPos(mgr *MultiRaidManager) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			Pos uint `json:"pos"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if err := mgr.SetMemberPos(ctx.UID, int(req.Pos)); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleRoomSetting(mgr *MultiRaidManager) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req map[string]any
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if err := mgr.UpdateSettings(ctx.UID, req); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleShareRoom(mgr *MultiRaidManager) HandlerFunc {
	return func(ctx *Context) (any, error) {
		room := mgr.GetPlayerRoom(ctx.UID)
		if room == nil {
			return errResp(), nil
		}
		return okResp(map[string]any{"shareCode": room.ID}), nil
	}
}

func handleQueryRoom(mgr *MultiRaidManager) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			RoomID string `json:"roomId"`
		}
		if len(ctx.Msg.Body) > 0 {
			_ = json.Unmarshal(ctx.Msg.Body, &req)
		}
		room := mgr.GetRoom(req.RoomID)
		if room == nil {
			return okResp(map[string]any{"room": nil}), nil
		}
		return okResp(map[string]any{"room": roomToMap(room)}), nil
	}
}

func handleQueryTeamRooms(mgr *MultiRaidManager) HandlerFunc {
	return func(ctx *Context) (any, error) {
		rooms := mgr.ListRooms()
		list := make([]map[string]any, 0, len(rooms))
		for _, r := range rooms {
			if r.TeamMode {
				list = append(list, roomToMap(r))
			}
		}
		return okResp(map[string]any{"rooms": list}), nil
	}
}

func handleGetCurrentRoom(mgr *MultiRaidManager) HandlerFunc {
	return func(ctx *Context) (any, error) {
		room := mgr.GetPlayerRoom(ctx.UID)
		if room == nil {
			return okResp(map[string]any{"room": nil}), nil
		}
		return okResp(map[string]any{"room": roomToMap(room)}), nil
	}
}

func handleGetPlayerRaidList(mgr *MultiRaidManager) HandlerFunc {
	return func(ctx *Context) (any, error) {
		rooms := mgr.ListRooms()
		list := make([]map[string]any, 0, len(rooms))
		for _, r := range rooms {
			list = append(list, roomToMap(r))
		}
		return okResp(map[string]any{"rooms": list}), nil
	}
}

func handleSearchRoomGlobal(mgr *MultiRaidManager) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			Keyword string `json:"keyword"`
		}
		if len(ctx.Msg.Body) > 0 {
			_ = json.Unmarshal(ctx.Msg.Body, &req)
		}
		rooms := mgr.SearchRooms(req.Keyword)
		list := make([]map[string]any, 0, len(rooms))
		for _, r := range rooms {
			list = append(list, roomToMap(r))
		}
		return okResp(map[string]any{"rooms": list}), nil
	}
}

func handleMultiStageInitialAction(mgr *MultiRaidManager, st *store.Store, t *config.Tables) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req raidCreateReq
		if len(ctx.Msg.Body) > 0 {
			_ = json.Unmarshal(ctx.Msg.Body, &req)
		}
		party := buildPartyFromReq(req, st, ctx.UID)
		if len(party) == 0 {
			party = buildPartyFromDeck(st, ctx.UID)
		}
		raidType := "normal"
		stageID := int(req.StageID)
		if stageID == 0 {
			stageID = int(req.RaidID)
		}
		room, err := mgr.StartBattle(ctx.UID, t, raidType, int(req.RaidID), stageID, party)
		if err != nil {
			slog.Warn("multiRaid startBattle", "uid", ctx.UID, "err", err)
			return errResp(), nil
		}
		uids := mgr.MemberUIDs(ctx.UID)
		ctx.PushToUsers(uids, "updateBattle", room.Battle.Snapshot())
		return okResp(map[string]any{"battle": room.Battle.Snapshot()}), nil
	}
}

func handleMultiBattleAction(mgr *MultiRaidManager, kind string) HandlerFunc {
	return func(ctx *Context) (any, error) {
		sess := mgr.GetBattle(ctx.UID)
		if sess == nil {
			return errResp(), nil
		}
		var req raidActionReq
		if len(ctx.Msg.Body) > 0 {
			_ = json.Unmarshal(ctx.Msg.Body, &req)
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
		uids := mgr.MemberUIDs(ctx.UID)
		snap := sess.Snapshot()
		ctx.PushToUsers(uids, "updateBattle", snap)
		return okResp(map[string]any{"battle": snap, "events": events}), nil
	}
}

func handleMultiCallSummon(mgr *MultiRaidManager) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req summonReq
		if len(ctx.Msg.Body) > 0 {
			_ = json.Unmarshal(ctx.Msg.Body, &req)
		}
		sess := mgr.GetBattle(ctx.UID)
		if sess == nil {
			return errResp(), nil
		}
		events := sess.CallSummon(req.SrcIdx, req.TgtIdx, int(req.SummonID))
		uids := mgr.MemberUIDs(ctx.UID)
		snap := sess.Snapshot()
		ctx.PushToUsers(uids, "updateBattle", snap)
		return okResp(map[string]any{"battle": snap, "events": events}), nil
	}
}

func handleMultiUseRaidItem(mgr *MultiRaidManager) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req raidItemReq
		if len(ctx.Msg.Body) > 0 {
			_ = json.Unmarshal(ctx.Msg.Body, &req)
		}
		sess := mgr.GetBattle(ctx.UID)
		if sess == nil {
			return errResp(), nil
		}
		events := sess.UseRaidItem(int(req.ItemID), req.TgtIdx)
		uids := mgr.MemberUIDs(ctx.UID)
		snap := sess.Snapshot()
		ctx.PushToUsers(uids, "updateBattle", snap)
		return okResp(map[string]any{"battle": snap, "events": events}), nil
	}
}

func handleMultiRetreat(mgr *MultiRaidManager) HandlerFunc {
	return func(ctx *Context) (any, error) {
		sess := mgr.GetBattle(ctx.UID)
		if sess == nil {
			return emptyResp(), nil
		}
		sess.Retreat()
		uids := mgr.MemberUIDs(ctx.UID)
		snap := sess.Snapshot()
		ctx.PushToUsers(uids, "updateBattle", snap)
		return emptyResp(), nil
	}
}

func handleMultiEmoji(mgr *MultiRaidManager, pushRoute string) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req map[string]any
		if len(ctx.Msg.Body) > 0 {
			_ = json.Unmarshal(ctx.Msg.Body, &req)
		} else {
			req = map[string]any{}
		}
		req["fromUid"] = uint(ctx.UID)
		uids := mgr.MemberUIDs(ctx.UID)
		ctx.PushToUsers(uids, pushRoute, req)
		return emptyResp(), nil
	}
}
