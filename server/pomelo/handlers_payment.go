package pomelo

import (
	"fmt"
	"log/slog"

	"eternaltree-ps/config"
	"eternaltree-ps/store"
)

type payItem struct {
	Count  int `json:"1"`
	ItemID int `json:"2"`
}

func findPayConfigByID(t *config.Tables, id int) map[string]any {
	return t.GetEntry("Client_PayConfig", fmt.Sprintf("%d", id))
}

func findPayConfigByProductID(t *config.Tables, productID string) map[string]any {
	tbl := t.Get("Client_PayConfig")
	if tbl == nil {
		return nil
	}
	for _, e := range tbl.Entries {
		if v, ok := e["9"]; ok {
			if s, ok := v.(string); ok && s == productID {
				return e
			}
		}
	}
	return nil
}

func payConfigInt(e map[string]any, field string) int {
	return tableInt(e, field)
}

func payConfigPayItem(e map[string]any) (payItem, bool) {
	v, ok := e["4"]
	if !ok {
		return payItem{}, false
	}
	m, ok := v.(map[string]any)
	if !ok {
		return payItem{}, false
	}
	return payItem{
		Count:  tableInt(m, "1"),
		ItemID: tableInt(m, "2"),
	}, true
}

func payConfigRecharge(e map[string]any) (extra, first int, ok bool) {
	v, exists := e["10"]
	if !exists {
		return 0, 0, false
	}
	m, ok2 := v.(map[string]any)
	if !ok2 {
		return 0, 0, false
	}
	return tableInt(m, "1"), tableInt(m, "2"), true
}

func grantPayRewards(st *store.Store, uid int64, e map[string]any) map[string]any {
	rewards := map[string]any{}
	var gemGain, goldGain int
	gem := payConfigInt(e, "1")
	if gem > 0 {
		newGem, err := st.AddGem(uid, gem)
		if err != nil {
			slog.Warn("grantPayRewards addGem", "uid", uid, "err", err)
		} else {
			gemGain = gem
			rewards["gem"] = uint(newGem)
		}
	}
	if extra, _, ok := payConfigRecharge(e); ok && extra > 0 {
		newGem, err := st.AddGem(uid, extra)
		if err == nil {
			gemGain += extra
			rewards["gem"] = uint(newGem)
		}
	}
	if goldGain > 0 {
		rewards["gold"] = uint(goldGain)
	}
	if gemGain > 0 {
		slog.Info("grantPayRewards", "uid", uid, "gem", gemGain)
	}
	return rewards
}

func buildShowRewards(rewards map[string]any) map[string]any {
	show := map[string]any{}
	if v, ok := rewards["gold"]; ok {
		show["gold"] = v
	}
	if v, ok := rewards["gem"]; ok {
		show["gem"] = v
	}
	if v, ok := rewards["items"]; ok {
		show["items"] = v
	}
	return show
}
