package pomelo

import (
	"encoding/json"
	"log/slog"
	"math/rand"
	"strconv"
	"time"

	"eternaltree-ps/config"
	"eternaltree-ps/store"
)

func RegisterGachaHandlers(r *Router, st *store.Store, t *config.Tables) {
	r.Register(R_logic_gacha_gacha, handleGacha(st, t))
	r.Register(R_logic_gacha_queryGachaRecord, handleQueryGachaRecord(st))
}

func handleGacha(st *store.Store, t *config.Tables) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			GachaID uint `json:"gachaId"`
			Count   uint `json:"count"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if req.Count == 0 {
			req.Count = 1
		}
		tbl := t.Get("Client_Gacha")
		if tbl == nil {
			return errResp(), nil
		}
		entry := tbl.Entries[jsonInt(req.GachaID)]
		if entry == nil {
			return errResp(), nil
		}
		cost := tableInt(entry, "13")
		totalCost := cost * int(req.Count)
		newGem, err := st.AddGem(ctx.UID, -totalCost)
		if err != nil {
			return errResp(), nil
		}
		ctx.Push("updateGem", map[string]any{"gem": uint(newGem)})

		rarityTiers := entry["10"].([]any)
		results := make([]map[string]any, 0, req.Count)
		for i := uint(0); i < req.Count; i++ {
			rarity := pickRarity(rarityTiers)
			charID := pickCharacterByRarity(t, rarity)
			rec := store.GachaRecord{
				GachaID: int(req.GachaID),
				CharID:  charID,
				Time:    time.Now().Unix(),
			}
			st.AddGachaRecord(ctx.UID, rec)
			results = append(results, map[string]any{
				"charId": uint(charID),
				"rarity": uint(rarity),
				"isNew":  true,
			})
		}
		slog.Info("gacha", "uid", ctx.UID, "gachaId", req.GachaID, "count", req.Count)
		pushCharacterListUpdate(ctx, st, ctx.UID)
		return okResp(map[string]any{"results": results}), nil
	}
}

func handleQueryGachaRecord(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			GachaID uint `json:"gachaId"`
		}
		json.Unmarshal(ctx.Msg.Body, &req)
		records, err := st.GetGachaRecords(ctx.UID, int(req.GachaID), 50)
		if err != nil {
			return errResp(), nil
		}
		list := make([]map[string]any, 0, len(records))
		for _, r := range records {
			list = append(list, map[string]any{
				"gachaId":  uint(r.GachaID),
				"charId":   uint(r.CharID),
				"summonId": uint(r.SummonID),
				"time":     int(r.Time),
			})
		}
		return okResp(map[string]any{"records": list}), nil
	}
}

func pickRarity(tiers []any) int {
	var totalWeight float64
	for _, t := range tiers {
		tm := t.(map[string]any)
		w, _ := tm["1"].(float64)
		totalWeight += w
	}
	r := rand.Float64() * totalWeight
	var acc float64
	for _, t := range tiers {
		tm := t.(map[string]any)
		w, _ := tm["1"].(float64)
		acc += w
		if r <= acc {
			rarity, _ := tm["2"].(float64)
			return int(rarity)
		}
	}
	return 1
}

func pickCharacterByRarity(t *config.Tables, rarity int) int {
	tbl := t.Get("Character")
	if tbl == nil {
		return 108010
	}
	var candidates []int
	for id, e := range tbl.Entries {
		r := tableInt(e, "2")
		if r == rarity || (rarity == 3 && r >= 3) {
			aid, err := strconv.Atoi(id)
			if err == nil {
				candidates = append(candidates, aid)
			}
		}
	}
	if len(candidates) == 0 {
		return 108010
	}
	return candidates[rand.Intn(len(candidates))]
}

func jsonInt(v uint) string {
	return strconv.FormatUint(uint64(v), 10)
}
