package pomelo

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"eternaltree-ps/config"
	"eternaltree-ps/store"
)

func RegisterPlayerHandlers(r *Router, st *store.Store, t *config.Tables) {
	r.Register(R_logic_player_setIcon, handleSetIcon(st))
	r.Register(R_logic_player_setHead, handleSetHead(st))
	r.Register(R_logic_player_setTitle, handleSetTitle(st))
	r.Register(R_logic_player_takeoffTitle, handleTakeoffTitle(st))
	r.Register(R_logic_player_setSex, handleSetSex(st))
	r.Register(R_logic_player_modRoleName, handleModRoleName(st))
	r.Register(R_logic_player_modIntroduction, handleModIntroduction(st))
	r.Register(R_logic_player_setFavoriteChars, handleSetFavoriteChars(st))
	r.Register(R_logic_player_setShowData, handleSetShowData(st))
	r.Register(R_logic_player_setPlayerAge, handleSetPlayerAge(st))
	r.Register(R_logic_player_saveRookieGuide, handleSaveRookieGuide)
	r.Register(R_logic_player_saveButtonClick, handleSaveButtonClick)
	r.Register(R_logic_player_useItem, handleUseItem(st))
	r.Register(R_logic_player_sellItems, handleSellItems(st))
	r.Register(R_logic_player_buyItem, handleBuyItem(st))
	r.Register(R_logic_player_buyTicket, handleBuyTicket(st))
	r.Register(R_logic_player_getPlayerAge, handleGetPlayerAge(st))
	r.Register(R_logic_player_getLastReturnTime, handleGetLastReturnTime)
	r.Register(R_logic_player_getLegendRank, handleGetLegendRank(st))
	r.Register(R_logic_player_getLevelBattleInfo, handleGetLevelBattleInfo)
	r.Register(R_logic_player_goodComment, handleGoodComment)
	r.Register(R_logic_player_upPlayerTalent, handleUpPlayerTalent)
	r.Register(R_logic_player_updateTradeBookmark, handleUpdateTradeBookmark)
	r.Register(R_logic_player_upgradeTradeBookmark, handleUpgradeTradeBookmark)
	r.Register(R_logic_player_getBattlePass, handleGetBattlePass)
	r.Register(R_logic_player_getGrowPlan, handleGetGrowPlan)
	r.Register(R_logic_player_getMonthCardList, handleGetMonthCardList)
	r.Register(R_logic_player_getPayRecords, handleGetPayRecords)
	r.Register(R_logic_player_buyBattlePassPoint, handleBuyBattlePassPoint)
	r.Register(R_logic_player_chooseReward, handleChooseReward)
	r.Register(R_logic_player_createOrderSign, handleCreateOrderSign(st, t))
	r.Register(R_logic_player_getRecordReward, handleGetRecordReward)
	r.Register(R_logic_player_receiveNewbieRankScore, handleReceiveNewbieRankScore)
	r.Register(R_logic_player_getNewbieDailyRank, handleGetNewbieDailyRank)
	r.Register(R_logic_player_getHistoryGuildRankList, handlePlayerRankList(st))
	r.Register(R_logic_player_getKetherTowerRankList, handlePlayerRankList(st))
	r.Register(R_logic_player_getKetherTowerRankShortList, handlePlayerRankList(st))
	r.Register(R_logic_player_getNewRelicRankList, handlePlayerRankList(st))
	r.Register(R_logic_player_getWorldRaidRankList, handlePlayerRankList(st))
	r.Register(R_logic_player_getWorldRaidRankReward, handleGetWorldRaidRankReward)
	r.Register(R_logic_player_getWorldRaidGlobalPointReward, handleGetWorldRaidGlobalPointReward)
	r.Register(R_logic_player_getWorldRaidPersonPointReward, handleGetWorldRaidPersonPointReward)
	r.Register(R_logic_player_getSelfKetherTowerData, handleGetSelfKetherTowerData)
	r.Register(R_logic_player_getSelfNewRelicData, handleGetSelfNewRelicData)
	r.Register(R_logic_player_getWorldRaidInfo, handleGetWorldRaidInfo)
	r.Register(R_logic_player_getWorldRaidLog, handleGetWorldRaidLog)
	r.Register(R_logic_player_resetKetherTowerLayer, handleResetKetherTowerLayer)
	r.Register(R_logic_player_submitKetherTowerLayer, handleSubmitKetherTowerLayer)
	r.Register(R_logic_player_takeNewRelciRankReward, handleTakeNewRelciRankReward)
	r.Register(R_logic_player_takeNewRelciReward, handleTakeNewRelciReward)
}

var emptyHandler HandlerFunc = func(ctx *Context) (any, error) {
	return emptyResp(), nil
}

var emptyRankHandler HandlerFunc = func(ctx *Context) (any, error) {
	return okResp(map[string]any{"rankList": []any{}}), nil
}

func handlePlayerRankList(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		rank, err := st.GetPlayerRank(100)
		if err != nil {
			slog.Warn("playerRankList", "err", err)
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

func handleSetIcon(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			IconID uint `json:"iconId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		u := store.NewRoleUpdate().Set("current_icon_id", req.IconID)
		if err := st.UpdatePlayerRole(ctx.UID, u); err != nil {
			slog.Warn("setIcon", "err", err)
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleSetHead(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			HeadID uint `json:"headId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		u := store.NewRoleUpdate().Set("current_head_id", req.HeadID)
		if err := st.UpdatePlayerRole(ctx.UID, u); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleSetTitle(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			TitleID uint `json:"titleId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		u := store.NewRoleUpdate().Set("current_title_id", req.TitleID)
		if err := st.UpdatePlayerRole(ctx.UID, u); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleTakeoffTitle(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		u := store.NewRoleUpdate().Set("current_title_id", 0)
		if err := st.UpdatePlayerRole(ctx.UID, u); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleSetSex(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			Sex uint `json:"sex"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		u := store.NewRoleUpdate().Set("sex", req.Sex)
		if err := st.UpdatePlayerRole(ctx.UID, u); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleModRoleName(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			RoleName string `json:"roleName"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		u := store.NewRoleUpdate().Set("role_name", req.RoleName)
		if err := st.UpdatePlayerRole(ctx.UID, u); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleModIntroduction(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			Introduction string `json:"introduction"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		u := store.NewRoleUpdate().Set("introduction", req.Introduction)
		if err := st.UpdatePlayerRole(ctx.UID, u); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleSetFavoriteChars(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			CharIDs []int `json:"charIds"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		u := store.NewRoleUpdate().SetFavoriteChars(req.CharIDs)
		if err := st.UpdatePlayerRole(ctx.UID, u); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleSetShowData(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			ShowType uint `json:"showType"`
			ShowID   uint `json:"showId"`
			ShowSkin uint `json:"showSkin"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		u := store.NewRoleUpdate().
			Set("show_type", req.ShowType).
			Set("show_id", req.ShowID).
			Set("show_skin", req.ShowSkin)
		if err := st.UpdatePlayerRole(ctx.UID, u); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleSetPlayerAge(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		return emptyResp(), nil
	}
}

func handleGetPlayerAge(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		return okResp(map[string]any{"age": uint(18)}), nil
	}
}

func handleGetLastReturnTime(ctx *Context) (any, error) {
	return okResp(map[string]any{"lastReturnTime": int(time.Now().Unix())}), nil
}

func handleGetLegendRank(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		role, err := st.GetPlayerRole(ctx.UID)
		if err != nil || role == nil {
			return okResp(map[string]any{
				"legendRank":    uint(0),
				"legendRankExp": uint(0),
			}), nil
		}
		return okResp(map[string]any{
			"legendRank":    uint(role.LegendRank),
			"legendRankExp": uint(role.LegendRankExp),
		}), nil
	}
}

func handleGetLevelBattleInfo(ctx *Context) (any, error) {
	return okResp(map[string]any{"battleList": []any{}}), nil
}

func handleUseItem(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			ItemID uint `json:"itemId"`
			Count  uint `json:"count"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if req.Count == 0 {
			req.Count = 1
		}
		if _, err := st.AddItem(ctx.UID, int(req.ItemID), -int(req.Count)); err != nil {
			return errResp(), nil
		}
		pushItemUpdate(ctx, st, ctx.UID, int(req.ItemID))
		return emptyResp(), nil
	}
}

func handleSellItems(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			Items []struct {
				ItemID uint `json:"itemId"`
				Count  uint `json:"count"`
			} `json:"items"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		var goldGain int
		for _, it := range req.Items {
			if _, err := st.AddItem(ctx.UID, int(it.ItemID), -int(it.Count)); err != nil {
				return errResp(), nil
			}
			pushItemUpdate(ctx, st, ctx.UID, int(it.ItemID))
			goldGain += int(it.Count) * 100
		}
		if goldGain > 0 {
			newGold, _ := st.AddGold(ctx.UID, goldGain)
			ctx.Push("updateGold", map[string]any{"gold": uint(newGold)})
		}
		return emptyResp(), nil
	}
}

func handleBuyItem(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		return emptyResp(), nil
	}
}

func handleBuyTicket(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		return emptyResp(), nil
	}
}

func pushItemUpdate(ctx *Context, st *store.Store, uid int64, itemID int) {
	items, err := st.GetItems(uid)
	if err != nil {
		return
	}
	var count uint
	for _, it := range items {
		if it.ItemID == itemID {
			count = uint(it.Count)
			break
		}
	}
	ctx.Push("updateItem", map[string]any{
		"itemId": uint(itemID),
		"count":  count,
	})
}

func handleCreateOrderSign(st *store.Store, t *config.Tables) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			GameMoney uint   `json:"gameMoney"`
			Op        uint   `json:"op"`
			Money     uint   `json:"money"`
			ProductID string `json:"productId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		outTradeNo := fmt.Sprintf("PS%d%d", ctx.UID, time.Now().UnixNano())
		resp := map[string]any{
			"code":       uint(200),
			"errMsg":     uint(0),
			"orderSign":  "",
			"outTradeNo": outTradeNo,
		}
		e := findPayConfigByProductID(t, req.ProductID)
		if e == nil {
			slog.Warn("createOrderSign product not found", "productId", req.ProductID)
			return resp, nil
		}
		rewards := grantPayRewards(st, ctx.UID, e)
		if gem, ok := rewards["gem"]; ok {
			ctx.Push("updateGem", map[string]any{"gem": gem})
		}
		showRewards := buildShowRewards(rewards)
		ctx.Push("notifyPayReward", map[string]any{"showRewards": showRewards})
		slog.Info("createOrderSign", "uid", ctx.UID, "productId", req.ProductID, "outTradeNo", outTradeNo)
		return resp, nil
	}
}

func handleGetBattlePass(ctx *Context) (any, error) {
	return okResp(map[string]any{"battlePass": map[string]any{}}), nil
}

func handleGetGrowPlan(ctx *Context) (any, error) {
	return okResp(map[string]any{"growPlan": map[string]any{}}), nil
}

func handleGetMonthCardList(ctx *Context) (any, error) {
	return okResp(map[string]any{"monthCards": []any{}}), nil
}

func handleGetPayRecords(ctx *Context) (any, error) {
	return okResp(map[string]any{"records": []any{}}), nil
}

func handleGetNewbieDailyRank(ctx *Context) (any, error) {
	return okResp(map[string]any{"rank": []any{}}), nil
}

func handleGetSelfKetherTowerData(ctx *Context) (any, error) {
	return okResp(map[string]any{"tower": map[string]any{}}), nil
}

func handleGetSelfNewRelicData(ctx *Context) (any, error) {
	return okResp(map[string]any{"relic": map[string]any{}}), nil
}

func handleGetWorldRaidInfo(ctx *Context) (any, error) {
	return okResp(map[string]any{"info": map[string]any{}}), nil
}

func handleGetWorldRaidLog(ctx *Context) (any, error) {
	return okResp(map[string]any{"logs": []any{}}), nil
}

func handleSaveRookieGuide(ctx *Context) (any, error) {
	return emptyResp(), nil
}

func handleSaveButtonClick(ctx *Context) (any, error) {
	return emptyResp(), nil
}

func handleGoodComment(ctx *Context) (any, error) {
	return emptyResp(), nil
}

func handleUpPlayerTalent(ctx *Context) (any, error) {
	return okResp(map[string]any{"talents": []any{}}), nil
}

func handleUpdateTradeBookmark(ctx *Context) (any, error) {
	return okResp(map[string]any{"bookmarks": []any{}}), nil
}

func handleUpgradeTradeBookmark(ctx *Context) (any, error) {
	return okResp(map[string]any{"bookmarks": []any{}}), nil
}

func handleBuyBattlePassPoint(ctx *Context) (any, error) {
	return emptyResp(), nil
}

func handleChooseReward(ctx *Context) (any, error) {
	return okResp(map[string]any{"rewards": []any{}}), nil
}

func handleGetRecordReward(ctx *Context) (any, error) {
	return okResp(map[string]any{"records": []any{}}), nil
}

func handleReceiveNewbieRankScore(ctx *Context) (any, error) {
	return emptyResp(), nil
}

func handleGetWorldRaidRankReward(ctx *Context) (any, error) {
	return okResp(map[string]any{"rewards": []any{}}), nil
}

func handleGetWorldRaidGlobalPointReward(ctx *Context) (any, error) {
	return okResp(map[string]any{"rewards": []any{}}), nil
}

func handleGetWorldRaidPersonPointReward(ctx *Context) (any, error) {
	return okResp(map[string]any{"rewards": []any{}}), nil
}

func handleResetKetherTowerLayer(ctx *Context) (any, error) {
	return emptyResp(), nil
}

func handleSubmitKetherTowerLayer(ctx *Context) (any, error) {
	return emptyResp(), nil
}

func handleTakeNewRelciRankReward(ctx *Context) (any, error) {
	return okResp(map[string]any{"rewards": []any{}}), nil
}

func handleTakeNewRelciReward(ctx *Context) (any, error) {
	return okResp(map[string]any{"rewards": []any{}}), nil
}
