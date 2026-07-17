package pomelo

import (
	"encoding/json"
	"log/slog"
	"time"

	"eternaltree-ps/config"
	"eternaltree-ps/store"
)

func RegisterStoreHandlers(r *Router, st *store.Store, t *config.Tables) {
	r.Register(R_logic_store_getDailyStore, handleGetDailyStore(st, t))
	r.Register(R_logic_store_getWeeklyStore, handleGetWeeklyStore(st, t))
	r.Register(R_logic_store_getTradeList, handleGetTradeList)
	r.Register(R_logic_store_buyDailyGoods, handleBuyDailyGoods(st, t))
	r.Register(R_logic_store_buyWeeklyGoods, handleBuyWeeklyGoods(st, t))
	r.Register(R_logic_store_drawEventBox, handleDrawEventBox)
	r.Register(R_logic_store_exchangeTrade, handleExchangeTrade)
	r.Register(R_logic_store_transferCash, handleTransferCash)
	r.Register(R_logic_store_queryEventBoxByEvent, handleQueryEventBoxByEvent)
	r.Register(R_logic_store_queryEventBoxRecord, handleQueryEventBoxRecord)
	r.Register(R_logic_store_simultaPayByMaterial, handleSimultaPayByMaterial(st, t))
}

func handleGetDailyStore(st *store.Store, t *config.Tables) HandlerFunc {
	return func(ctx *Context) (any, error) {
		goods := buildStoreGoods(t, "DailyStore")
		bought, _ := st.GetStoreDaily(ctx.UID)
		boughtMap := make(map[int]int, len(bought))
		for _, b := range bought {
			boughtMap[b.StoreID] = b.BoughtCount
		}
		list := make([]map[string]any, 0, len(goods))
		for _, g := range goods {
			list = append(list, map[string]any{
				"storeId":     uint(g["id"]),
				"itemId":      uint(g["itemId"]),
				"count":       uint(g["count"]),
				"price":       uint(g["price"]),
				"currency":    uint(g["currency"]),
				"boughtCount": uint(boughtMap[g["id"]]),
			})
		}
		return okResp(map[string]any{
			"goods":       list,
			"refreshTime": int(time.Now().Unix()),
		}), nil
	}
}

func handleGetWeeklyStore(st *store.Store, t *config.Tables) HandlerFunc {
	return func(ctx *Context) (any, error) {
		return okResp(map[string]any{
			"goods":       []any{},
			"refreshTime": int(time.Now().Unix()),
		}), nil
	}
}

func handleGetTradeList(ctx *Context) (any, error) {
	return okResp(map[string]any{"trades": []any{}}), nil
}

func handleBuyDailyGoods(st *store.Store, t *config.Tables) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			StoreID uint `json:"storeId"`
			Count   uint `json:"count"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if req.Count == 0 {
			req.Count = 1
		}
		goods := buildStoreGoods(t, "DailyStore")
		var g map[string]int
		for _, gg := range goods {
			if gg["id"] == int(req.StoreID) {
				g = gg
				break
			}
		}
		if g == nil {
			return errResp(), nil
		}
		totalPrice := g["price"] * int(req.Count)
		var leftMoney int
		var err error
		if g["currency"] == 1 {
			leftMoney, err = st.AddGold(ctx.UID, -totalPrice)
			if err != nil {
				return errResp(), nil
			}
			ctx.Push("updateGold", map[string]any{"gold": uint(leftMoney)})
		} else {
			leftMoney, err = st.AddGem(ctx.UID, -totalPrice)
			if err != nil {
				return errResp(), nil
			}
			ctx.Push("updateGem", map[string]any{"gem": uint(leftMoney)})
		}
		newCount, _ := st.AddItem(ctx.UID, g["itemId"], g["count"]*int(req.Count))
		ctx.Push("updateItem", map[string]any{
			"itemId": uint(g["itemId"]),
			"count":  uint(newCount),
		})
		boughtCnt, _ := st.IncrStoreDaily(ctx.UID, int(req.StoreID))
		slog.Info("buyDailyGoods", "uid", ctx.UID, "storeId", req.StoreID, "bought", boughtCnt)
		return okResp(map[string]any{"boughtCount": uint(boughtCnt)}), nil
	}
}

func handleBuyWeeklyGoods(st *store.Store, t *config.Tables) HandlerFunc {
	return func(ctx *Context) (any, error) {
		return emptyResp(), nil
	}
}

func buildStoreGoods(t *config.Tables, tableName string) []map[string]int {
	tbl := t.Get(tableName)
	if tbl == nil {
		return nil
	}
	out := make([]map[string]int, 0, tbl.Len())
	for _, e := range tbl.Entries {
		g := map[string]int{
			"id":       tableInt(e, "1"),
			"itemId":   tableInt(e, "4"),
			"count":    tableInt(e, "6"),
			"price":    tableInt(e, "7"),
			"currency": tableInt(e, "5"),
		}
		out = append(out, g)
	}
	return out
}

func tableInt(e map[string]any, field string) int {
	if e == nil {
		return 0
	}
	v, ok := e[field]
	if !ok {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	}
	return 0
}

func handleSimultaPayByMaterial(st *store.Store, t *config.Tables) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			ProductID uint `json:"productId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		e := findPayConfigByID(t, int(req.ProductID))
		if e == nil {
			slog.Warn("simultaPayByMaterial config not found", "id", req.ProductID)
			return errResp(), nil
		}
		if pi, ok := payConfigPayItem(e); ok && pi.ItemID > 0 && pi.Count > 0 {
			if _, err := st.AddItem(ctx.UID, pi.ItemID, -pi.Count); err != nil {
				slog.Warn("simultaPayByMaterial consume item", "uid", ctx.UID, "item", pi.ItemID, "err", err)
				return errResp(), nil
			}
			pushItemUpdate(ctx, st, ctx.UID, pi.ItemID)
		}
		rewards := grantPayRewards(st, ctx.UID, e)
		if gem, ok := rewards["gem"]; ok {
			ctx.Push("updateGem", map[string]any{"gem": gem})
		}
		showRewards := buildShowRewards(rewards)
		slog.Info("simultaPayByMaterial", "uid", ctx.UID, "payConfigId", req.ProductID)
		return okResp(map[string]any{"showRewards": showRewards}), nil
	}
}

func handleDrawEventBox(ctx *Context) (any, error) {
	return okResp(map[string]any{"rewards": []any{}}), nil
}

func handleQueryEventBoxByEvent(ctx *Context) (any, error) {
	return okResp(map[string]any{"eventBox": []any{}}), nil
}

func handleQueryEventBoxRecord(ctx *Context) (any, error) {
	return okResp(map[string]any{"records": []any{}}), nil
}

func handleExchangeTrade(ctx *Context) (any, error) {
	return okResp(map[string]any{"trades": []any{}}), nil
}

func handleTransferCash(ctx *Context) (any, error) {
	return emptyResp(), nil
}
