package pomelo

import (
	"log/slog"
	"strconv"
	"time"

	"eternaltree-ps/config"
	"eternaltree-ps/store"
)

func pushAllData(ctx *Context, st *store.Store, uid int64, t *config.Tables) {
	pushPlayerLevel(ctx, st, uid)
	pushCharacterList(ctx, st, uid)
	pushWeaponList(ctx, st, uid)
	pushSummonList(ctx, st, uid)
	pushItemList(ctx, st, uid)
	pushDeckList(ctx, st, uid)
	pushPlayerMessageList(ctx)
	pushInterfaceData(ctx)
	pushServerTime(ctx)
	pushSkinsList(ctx, t)
	pushIconsList(ctx, t)
	pushHeadsList(ctx, t)
	pushTitlesList(ctx, t)
	pushBattleList(ctx, t)
	pushDaySign(ctx, st, uid)

	emptyPushes := map[string]map[string]any{
		"sendJobList":              {"jobs": []any{}},
		"sendCoreList":             {"cores": []any{}},
		"sendTalentList":           {"talents": []any{}},
		"sendPledgeList":           {"pledges": []any{}},
		"sendPlayerTalentList":     {"talents": []any{}},
		"sendUltCoreList":          {"ultCores": []any{}},
		"sendTaskList":             {"tasks": []any{}},
		"sendSummonCollectionList": {"summons": []any{}},
		"sendCoreCollectionList":   {"cores": []any{}},
		"sendGachaRecords":         {"records": []any{}},
		"sendCraftRecords":         {"records": []any{}},
		"sendDailyCntList":         {"dailyCnts": []any{}},
		"sendDailyCntRecords":      {"records": []any{}},
		"sendExRewardRecords":      {"records": []any{}},
		"sendSupports":             {"supports": []any{}},
		"sendSpCharPaList":         {"spCharPas": []any{}},
		"sendSpCharTalentList":     {"spCharTalents": []any{}},
		"sendTradeBookmarkList":    {"bookmarks": []any{}},
	}
	for route, data := range emptyPushes {
		if err := ctx.Push(route, data); err != nil {
			slog.Warn("push empty list failed", "route", route, "err", err)
		}
	}
}

func pushSkinsList(ctx *Context, t *config.Tables) {
	tbl := t.Get("Skin")
	if tbl == nil {
		ctx.Push("sendSkinsList", map[string]any{"skins": []any{}})
		return
	}
	skins := make([]any, 0, len(tbl.Entries))
	for id := range tbl.Entries {
		if n, err := strconv.Atoi(id); err == nil {
			skins = append(skins, uint(n))
		}
	}
	ctx.Push("sendSkinsList", map[string]any{"skins": skins})
}

func pushCharacterList(ctx *Context, st *store.Store, uid int64) {
	chars, err := st.GetCharacters(uid)
	if err != nil {
		slog.Warn("push characterList", "err", err)
		return
	}
	list := make([]map[string]any, 0, len(chars))
	for _, c := range chars {
		list = append(list, map[string]any{
			"characterId": uint(c.CharacterID),
			"level":       uint(c.Level),
			"exp":         uint(c.Exp),
			"evolution":   uint(c.Evolution),
			"getTime":     int(c.GetTime),
			"skinId":      uint(c.SkinID),
			"stage":       uint(c.Stage),
			"trustLevel":  uint(c.TrustLevel),
			"trust":       uint(c.Trust),
			"rewardLevel": uint(c.RewardLevel),
		})
	}
	ctx.Push("sendCharacterList", map[string]any{"characters": list})
}

func pushWeaponList(ctx *Context, st *store.Store, uid int64) {
	weapons, err := st.GetWeapons(uid)
	if err != nil {
		slog.Warn("push weaponList", "err", err)
		return
	}
	list := make([]map[string]any, 0, len(weapons))
	for _, w := range weapons {
		list = append(list, map[string]any{
			"uniqueId":   w.UniqueID,
			"weaponId":   uint(w.WeaponID),
			"level":      uint(w.Level),
			"exp":        uint(w.Exp),
			"evolution":  uint(w.Evolution),
			"skillLevel": uint(w.SkillLevel),
			"chips":      []any{},
			"getTime":    int(w.GetTime),
			"slots":      []any{},
		})
	}
	ctx.Push("sendWeaponList", map[string]any{"weapons": list})
}

func pushSummonList(ctx *Context, st *store.Store, uid int64) {
	summons, err := st.GetSummons(uid)
	if err != nil {
		slog.Warn("push summonList", "err", err)
		return
	}
	list := make([]map[string]any, 0, len(summons))
	for _, s := range summons {
		list = append(list, map[string]any{
			"uniqueId":  s.UniqueID,
			"summonId":  uint(s.SummonID),
			"evolution": uint(s.Evolution),
			"locked":    uint(s.Locked),
			"getTime":   int(s.GetTime),
			"talent":    uint(s.Talent),
		})
	}
	ctx.Push("sendSummonList", map[string]any{"summons": list})
}

func pushItemList(ctx *Context, st *store.Store, uid int64) {
	items, err := st.GetItems(uid)
	if err != nil {
		slog.Warn("push itemList", "err", err)
		return
	}
	list := make([]map[string]any, 0, len(items))
	for _, it := range items {
		list = append(list, map[string]any{
			"itemId": uint(it.ItemID),
			"count":  uint(it.Count),
		})
	}
	ctx.Push("sendItemList", map[string]any{"items": list})
}

func pushDeckList(ctx *Context, st *store.Store, uid int64) {
	decks, err := st.GetDecks(uid)
	if err != nil {
		slog.Warn("push deckList", "err", err)
		return
	}
	list := make([]map[string]any, 0, len(decks))
	for _, d := range decks {
		chars := make([]uint, 0, len(d.CharacterIDs))
		for _, c := range d.CharacterIDs {
			chars = append(chars, uint(c))
		}
		skills := make([]uint, 0, len(d.SkillIDs))
		for _, s := range d.SkillIDs {
			skills = append(skills, uint(s))
		}
		list = append(list, map[string]any{
			"deckId":      uint(d.DeckID),
			"mainWeapon":  d.MainWeapon,
			"comment":     d.Comment,
			"skills":      skills,
			"characters":  chars,
			"cores":       []any{},
			"summons":     []any{},
			"formationId": uint(d.FormationID),
			"talentId":    uint(d.TalentID),
			"element":     uint(d.Element),
		})
	}
	ctx.Push("sendDeckList", map[string]any{"decks": list})
}

func pushPlayerMessageList(ctx *Context) {
	ctx.Push("sendPlayerMessageList", map[string]any{"messages": []any{}})
}

func pushInterfaceData(ctx *Context) {
	ctx.Push("sendInterfaceData", map[string]any{
		"showType": uint(0),
		"showId":   uint(0),
		"showSkin": uint(0),
	})
}

func pushServerTime(ctx *Context) {
	ctx.Push("notifyServerTime", map[string]any{"serverTime": int(pushTime())})
}

func pushIconsList(ctx *Context, t *config.Tables) {
	tbl := t.Get("Character")
	if tbl == nil {
		ctx.Push("sendIconsList", map[string]any{"icons": []any{}})
		return
	}
	icons := make([]any, 0, tbl.Len())
	for id := range tbl.Entries {
		if n, err := strconv.Atoi(id); err == nil {
			icons = append(icons, uint(n))
		}
	}
	ctx.Push("sendIconsList", map[string]any{"icons": icons})
}

func pushHeadsList(ctx *Context, t *config.Tables) {
	heads := collectTableIDs(t, "Head")
	headFrames := collectTableIDs(t, "HeadFrame")
	ctx.Push("sendHeadsList", map[string]any{
		"heads":      heads,
		"headFrames": headFrames,
	})
}

func pushTitlesList(ctx *Context, t *config.Tables) {
	titles := collectTableIDs(t, "Title")
	ctx.Push("sendTitlesList", map[string]any{"titles": titles})
}

func pushBattleList(ctx *Context, t *config.Tables) {
	tbl := t.Get("Client_BattleStage")
	if tbl == nil {
		ctx.Push("sendBattleList", map[string]any{"battles": []any{}})
		return
	}
	battles := make([]any, 0, tbl.Len())
	for id, e := range tbl.Entries {
		bid, err := strconv.Atoi(id)
		if err != nil {
			continue
		}
		if _, ok := e["38"]; !ok {
			continue
		}
		battles = append(battles, map[string]any{
			"battleId":    uint(bid),
			"star":        uint(3),
			"clearCount":  uint(1),
			"isFirst":     false,
			"isClear":     true,
			"battleCount": uint(1),
		})
	}
	ctx.Push("sendBattleList", map[string]any{"battles": battles})
}

func pushDaySign(ctx *Context, st *store.Store, uid int64) {
	si, _ := st.GetSignin(uid)
	if si == nil {
		si = &store.PlayerSignin{}
	}
	now := time.Now().Unix()
	signed := isSameDay(si.LastSignTime, now)
	var dayCnt uint
	var lastSignTime int
	if signed {
		dayCnt = 1
		lastSignTime = int(si.LastSignTime)
	}
	ctx.Push("sendDaySign", map[string]any{
		"signList": []map[string]any{
			{
				"signId":       uint(10000),
				"signCnt":      uint(si.TotalSignCount),
				"dayCnt":       dayCnt,
				"lastSignTime": lastSignTime,
			},
		},
	})
}

func pushPlayerLevel(ctx *Context, st *store.Store, uid int64) {
	role, err := st.GetPlayerRole(uid)
	if err != nil || role == nil {
		return
	}
	ctx.Push("updatePlayerLevel", map[string]any{
		"exp": uint(role.Exp),
	})
	ctx.Push("updateLegendRank", map[string]any{
		"legendRank":    uint(role.LegendRank),
		"legendRankExp": uint(role.LegendRankExp),
	})
}

func collectTableIDs(t *config.Tables, name string) []any {
	tbl := t.Get(name)
	if tbl == nil {
		return []any{}
	}
	out := make([]any, 0, tbl.Len())
	for id := range tbl.Entries {
		if n, err := strconv.Atoi(id); err == nil {
			out = append(out, uint(n))
		}
	}
	return out
}
