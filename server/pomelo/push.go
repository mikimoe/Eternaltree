package pomelo

import (
	"log/slog"

	"eternaltree-ps/store"
)

func pushAllData(ctx *Context, st *store.Store, uid int64) {
	pushCharacterList(ctx, st, uid)
	pushWeaponList(ctx, st, uid)
	pushSummonList(ctx, st, uid)
	pushItemList(ctx, st, uid)
	pushDeckList(ctx, st, uid)
	pushPlayerMessageList(ctx)
	pushInterfaceData(ctx)
	pushServerTime(ctx)

	emptyPushes := map[string]map[string]any{
		"sendJobList":              {"jobs": []any{}},
		"sendCoreList":             {"cores": []any{}},
		"sendTalentList":           {"talents": []any{}},
		"sendPledgeList":           {"pledges": []any{}},
		"sendPlayerTalentList":     {"talents": []any{}},
		"sendUltCoreList":          {"ultCores": []any{}},
		"sendTaskList":             {"tasks": []any{}},
		"sendBattleList":           {"battles": []any{}},
		"sendIconsList":            {"icons": []any{}},
		"sendHeadsList":            {"heads": []any{}},
		"sendSkinsList":            {"skins": []any{}},
		"sendTitlesList":           {"titles": []any{}},
		"sendSummonCollectionList": {"summons": []any{}},
		"sendCoreCollectionList":   {"cores": []any{}},
		"sendGachaRecords":         {"records": []any{}},
		"sendCraftRecords":         {"records": []any{}},
		"sendDailyCntList":         {"dailyCnts": []any{}},
		"sendDailyCntRecords":      {"records": []any{}},
		"sendExRewardRecords":      {"records": []any{}},
		"sendDaySign":              {"daySignCount": uint(0), "totalSignCount": uint(0), "signed": false},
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
			"level":        uint(c.Level),
			"exp":          uint(c.Exp),
			"evolution":    uint(c.Evolution),
			"getTime":      int(c.GetTime),
			"skinId":       uint(c.SkinID),
			"stage":        uint(c.Stage),
			"trustLevel":   uint(c.TrustLevel),
			"trust":        uint(c.Trust),
			"rewardLevel":  uint(c.RewardLevel),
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
			"uniqueId":    w.UniqueID,
			"weaponId":    uint(w.WeaponID),
			"level":       uint(w.Level),
			"exp":         uint(w.Exp),
			"evolution":   uint(w.Evolution),
			"skillLevel":  uint(w.SkillLevel),
			"chips":       []any{},
			"getTime":     int(w.GetTime),
			"slots":       []any{},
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
