package pomelo

import (
	"encoding/json"
	"log/slog"

	"eternaltree-ps/store"
)

func RegisterGuildHandlers(r *Router, st *store.Store) {
	// guildHandler
	r.Register(R_guild_guild_createGuild, handleCreateGuild(st))
	r.Register(R_guild_guild_quitGuild, handleQuitGuild(st))
	r.Register(R_guild_guild_sendJoinRequest, handleSendJoinRequest(st))
	r.Register(R_guild_guild_verifyJoinRequest, handleVerifyJoinRequest(st))
	r.Register(R_guild_guild_kickGuildMember, handleKickGuildMember(st))
	r.Register(R_guild_guild_modifyGuildName, handleModifyGuildName(st))
	r.Register(R_guild_guild_modifyGuildComment, handleModifyGuildComment(st))
	r.Register(R_guild_guild_modifyGuildAuthType, handleModifyGuildAuthType(st))
	r.Register(R_guild_guild_promoteMemberLvl, handlePromoteMemberLvl(st))
	r.Register(R_guild_guild_demoteMemberLvl, handleDemoteMemberLvl(st))
	r.Register(R_guild_guild_promoteOwner, handlePromoteOwner(st))
	r.Register(R_guild_guild_kickOwner, handleGuildOk)
	r.Register(R_guild_guild_guildSignin, handleGuildOk)
	r.Register(R_guild_guild_guildDonateMoney, handleGuildOk)
	r.Register(R_guild_guild_guildDonateItem, handleGuildOk)
	r.Register(R_guild_guild_transferPoints, handleGuildOk)
	r.Register(R_guild_guild_levelupGuildShop, handleGuildOk)
	r.Register(R_guild_guild_levelupGuildSupply, handleGuildOk)
	r.Register(R_guild_guild_levelupGuildTask, handleGuildOk)
	r.Register(R_guild_guild_levelupRaidBuff, handleGuildOk)
	r.Register(R_guild_guild_levelupRaidItem, handleGuildOk)
	r.Register(R_guild_guild_activeRaidBuff, handleGuildOk)
	r.Register(R_guild_guild_activeRaidItem, handleGuildOk)

	// guildExHandler
	r.Register(R_guild_guildEx_searchGuild, handleSearchGuild(st))
	r.Register(R_guild_guildEx_searchGuildById, handleSearchGuildById(st))
	r.Register(R_guild_guildEx_getMyGuildInfo, handleGetMyGuildInfo(st))
	r.Register(R_guild_guildEx_getPersonalGuildInfo, handleGetPersonalGuildInfo(st))
	r.Register(R_guild_guildEx_getGuildMembers, handleGetGuildMembers(st))
	r.Register(R_guild_guildEx_getNewGuildMemberList, handleGetGuildMembers(st))
	r.Register(R_guild_guildEx_getJoinRequestList, handleGetJoinRequestList(st))
	r.Register(R_guild_guildEx_clearJoinRequest, handleClearJoinRequest(st))
	r.Register(R_guild_guildEx_getRank, handleGuildRank)
	r.Register(R_guild_guildEx_getMemberBattleRank, handleGuildRank)
	r.Register(R_guild_guildEx_getMyBattleRank, handleGuildRank)
	r.Register(R_guild_guildEx_getNewGuildBattleInfo, handleGuildBattleInfo)
	r.Register(R_guild_guildEx_memberBattleRankReward, handleGuildRewards)
	r.Register(R_guild_guildEx_newbieBattle, handleGuildOk)
	r.Register(R_guild_guildEx_receiveBattleGuildReward, handleGuildRewards)
	r.Register(R_guild_guildEx_receiveBattleReward, handleGuildRewards)
	r.Register(R_guild_guildEx_resetNewGuildBattleTeam, handleGuildOk)

	// guildSupplyHandler
	r.Register(R_guild_guildSupply_sendSupply, handleGuildOk)

	// guildTaskHandler
	r.Register(R_guild_guildTask_getTaskList, handleGuildTaskList)
	r.Register(R_guild_guildTask_acceptTask, handleGuildOk)
	r.Register(R_guild_guildTask_cancelTask, handleGuildOk)
	r.Register(R_guild_guildTask_freshTaskPool, handleGuildTaskList)
	r.Register(R_guild_guildTask_queryTaskPool, handleGuildTaskList)
	r.Register(R_guild_guildTask_recevieTaskReward, handleGuildRewards)
}

func guildInfoMap(g *store.Guild) map[string]any {
	return map[string]any{
		"guildId":   uint(g.ID),
		"name":      g.Name,
		"comment":   g.Comment,
		"ownerUid":  uint(g.OwnerUID),
		"authType":  uint(g.AuthType),
		"level":     uint(g.Level),
		"exp":       uint(g.Exp),
		"createdAt": int(g.CreatedAt),
	}
}

func handleCreateGuild(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			Name    string `json:"name"`
			Comment string `json:"comment"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		existing, _ := st.GetGuildByMember(ctx.UID)
		if existing != nil {
			return errResp(), nil
		}
		g, err := st.CreateGuild(req.Name, req.Comment, ctx.UID)
		if err != nil {
			slog.Warn("createGuild", "err", err)
			return errResp(), nil
		}
		return okResp(map[string]any{"guildInfo": guildInfoMap(g)}), nil
	}
}

func handleQuitGuild(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		g, _ := st.GetGuildByMember(ctx.UID)
		if g == nil {
			return errResp(), nil
		}
		if g.OwnerUID == ctx.UID {
			st.DeleteGuild(g.ID)
		} else {
			st.RemoveGuildMember(g.ID, ctx.UID)
		}
		return emptyResp(), nil
	}
}

func handleSendJoinRequest(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			GuildID uint `json:"guildId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		g, _ := st.GetGuild(int64(req.GuildID))
		if g == nil {
			return errResp(), nil
		}
		st.AddJoinRequest(g.ID, ctx.UID)
		return emptyResp(), nil
	}
}

func handleVerifyJoinRequest(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			RequestID uint `json:"requestId"`
			Accept    bool `json:"accept"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		g, _ := st.GetGuildByMember(ctx.UID)
		if g == nil || g.OwnerUID != ctx.UID {
			return errResp(), nil
		}
		requests, _ := st.GetJoinRequests(g.ID)
		var targetUID int64
		for _, r := range requests {
			if r.ID == int64(req.RequestID) {
				targetUID = r.UID
				break
			}
		}
		if targetUID == 0 {
			return errResp(), nil
		}
		st.RemoveJoinRequest(int64(req.RequestID))
		if req.Accept {
			st.AddGuildMember(g.ID, targetUID, 0)
		}
		return emptyResp(), nil
	}
}

func handleKickGuildMember(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			TargetUID uint `json:"targetUid"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		g, _ := st.GetGuildByMember(ctx.UID)
		if g == nil || g.OwnerUID != ctx.UID {
			return errResp(), nil
		}
		st.RemoveGuildMember(g.ID, int64(req.TargetUID))
		return emptyResp(), nil
	}
}

func handleModifyGuildName(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		g, _ := st.GetGuildByMember(ctx.UID)
		if g == nil {
			return errResp(), nil
		}
		st.UpdateGuild(g.ID, &req.Name, nil, nil)
		return emptyResp(), nil
	}
}

func handleModifyGuildComment(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			Comment string `json:"comment"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		g, _ := st.GetGuildByMember(ctx.UID)
		if g == nil {
			return errResp(), nil
		}
		st.UpdateGuild(g.ID, nil, &req.Comment, nil)
		return emptyResp(), nil
	}
}

func handleModifyGuildAuthType(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			AuthType int `json:"authType"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		g, _ := st.GetGuildByMember(ctx.UID)
		if g == nil || g.OwnerUID != ctx.UID {
			return errResp(), nil
		}
		st.UpdateGuild(g.ID, nil, nil, &req.AuthType)
		return emptyResp(), nil
	}
}

func handlePromoteMemberLvl(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			TargetUID uint `json:"targetUid"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		g, _ := st.GetGuildByMember(ctx.UID)
		if g == nil || g.OwnerUID != ctx.UID {
			return errResp(), nil
		}
		st.UpdateGuildMemberRole(g.ID, int64(req.TargetUID), 1)
		return emptyResp(), nil
	}
}

func handleDemoteMemberLvl(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			TargetUID uint `json:"targetUid"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		g, _ := st.GetGuildByMember(ctx.UID)
		if g == nil || g.OwnerUID != ctx.UID {
			return errResp(), nil
		}
		st.UpdateGuildMemberRole(g.ID, int64(req.TargetUID), 0)
		return emptyResp(), nil
	}
}

func handlePromoteOwner(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			TargetUID uint `json:"targetUid"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		g, _ := st.GetGuildByMember(ctx.UID)
		if g == nil || g.OwnerUID != ctx.UID {
			return errResp(), nil
		}
		st.TransferGuildOwner(g.ID, int64(req.TargetUID))
		return emptyResp(), nil
	}
}

func handleSearchGuild(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			Name  string `json:"name"`
			Limit int    `json:"limit"`
		}
		json.Unmarshal(ctx.Msg.Body, &req)
		guilds, err := st.SearchGuildsByName(req.Name, req.Limit)
		if err != nil {
			return errResp(), nil
		}
		list := make([]any, 0, len(guilds))
		for _, g := range guilds {
			list = append(list, guildInfoMap(g))
		}
		return okResp(map[string]any{"guildList": list}), nil
	}
}

func handleSearchGuildById(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			GuildID uint `json:"guildId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		g, _ := st.GetGuild(int64(req.GuildID))
		if g == nil {
			return okResp(map[string]any{"guildInfo": map[string]any{}}), nil
		}
		return okResp(map[string]any{"guildInfo": guildInfoMap(g)}), nil
	}
}

func handleGetMyGuildInfo(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		g, _ := st.GetGuildByMember(ctx.UID)
		if g == nil {
			return okResp(map[string]any{"guildInfo": map[string]any{}}), nil
		}
		return okResp(map[string]any{"guildInfo": guildInfoMap(g)}), nil
	}
}

func handleGetPersonalGuildInfo(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		g, _ := st.GetGuildByMember(ctx.UID)
		if g == nil {
			return okResp(map[string]any{"guildInfo": map[string]any{}}), nil
		}
		return okResp(map[string]any{"guildInfo": guildInfoMap(g)}), nil
	}
}

func handleGetGuildMembers(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		g, _ := st.GetGuildByMember(ctx.UID)
		if g == nil {
			return okResp(map[string]any{"members": []any{}}), nil
		}
		members, err := st.GetGuildMembers(g.ID)
		if err != nil {
			return errResp(), nil
		}
		list := make([]any, 0, len(members))
		for _, m := range members {
			list = append(list, map[string]any{
				"uid":          uint(m.UID),
				"role":         uint(m.Role),
				"joinTime":     int(m.JoinTime),
				"contribution": uint(m.Contribution),
			})
		}
		return okResp(map[string]any{"members": list}), nil
	}
}

func handleGetJoinRequestList(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		g, _ := st.GetGuildByMember(ctx.UID)
		if g == nil {
			return okResp(map[string]any{"requests": []any{}}), nil
		}
		requests, err := st.GetJoinRequests(g.ID)
		if err != nil {
			return errResp(), nil
		}
		list := make([]any, 0, len(requests))
		for _, r := range requests {
			list = append(list, map[string]any{
				"requestId": uint(r.ID),
				"uid":       uint(r.UID),
				"createdAt": int(r.CreatedAt),
			})
		}
		return okResp(map[string]any{"requests": list}), nil
	}
}

func handleClearJoinRequest(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		g, _ := st.GetGuildByMember(ctx.UID)
		if g == nil || g.OwnerUID != ctx.UID {
			return errResp(), nil
		}
		st.ClearJoinRequests(g.ID)
		return emptyResp(), nil
	}
}

func handleGuildRank(ctx *Context) (any, error) {
	return okResp(map[string]any{"rankList": []any{}}), nil
}

func handleGuildBattleInfo(ctx *Context) (any, error) {
	return okResp(map[string]any{"battleInfo": map[string]any{}}), nil
}

func handleGuildTaskList(ctx *Context) (any, error) {
	return okResp(map[string]any{"tasks": []any{}}), nil
}

func handleGuildOk(ctx *Context) (any, error) {
	return emptyResp(), nil
}

func handleGuildRewards(ctx *Context) (any, error) {
	return okResp(map[string]any{"rewards": []any{}}), nil
}
