package pomelo

import (
	"encoding/json"
	"time"

	"eternaltree-ps/store"
)

func RegisterSignHandlers(r *Router, st *store.Store) {
	r.Register(R_logic_sign_doDaySign, handleDoDaySign(st))
	r.Register(R_logic_sign_doSign, handleDoSign(st))
	r.Register(R_logic_sign_useGiftCode, handleUseGiftCode)
}

func handleDoDaySign(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		now := time.Now().Unix()
		si, _ := st.GetSignin(ctx.UID)
		if si == nil {
			si = &store.PlayerSignin{}
		}
		if !isSameDay(si.LastSignTime, now) {
			si.DaySignCount++
			si.TotalSignCount++
			si.LastSignTime = now
			if si.DaySignCount > 7 {
				si.DaySignCount = 1
			}
			st.UpsertSignin(ctx.UID, *si)
		}
		newGold, _ := st.AddGold(ctx.UID, 1000*si.DaySignCount)
		ctx.Push("updateGold", map[string]any{"gold": uint(newGold)})
		ctx.Push("updateDaySign", map[string]any{
			"record": map[string]any{
				"signId":       uint(10000),
				"signCnt":      uint(si.TotalSignCount),
				"dayCnt":       uint(1),
				"lastSignTime": int(si.LastSignTime),
			},
		})
		return okResp(nil), nil
	}
}

func handleDoSign(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			SignID uint `json:"signId"`
		}
		json.Unmarshal(ctx.Msg.Body, &req)

		now := time.Now().Unix()
		si, _ := st.GetSignin(ctx.UID)
		if si == nil {
			si = &store.PlayerSignin{}
		}
		if !isSameDay(si.LastSignTime, now) {
			si.DaySignCount++
			si.TotalSignCount++
			si.LastSignTime = now
			if si.DaySignCount > 7 {
				si.DaySignCount = 1
			}
			st.UpsertSignin(ctx.UID, *si)
		}
		ctx.Push("updateDaySign", map[string]any{
			"record": map[string]any{
				"signId":       uint(10000),
				"signCnt":      uint(si.TotalSignCount),
				"dayCnt":       uint(1),
				"lastSignTime": int(si.LastSignTime),
			},
		})
		return okResp(map[string]any{
			"showRewards": map[string]any{
				"gold":       uint(0),
				"gem":        uint(0),
				"items":      []any{},
				"weapons":    []any{},
				"characters": []any{},
				"summons":    []any{},
			},
		}), nil
	}
}

func isSameDay(t1, t2 int64) bool {
	d1 := time.Unix(t1, 0)
	d2 := time.Unix(t2, 0)
	return d1.Year() == d2.Year() && d1.Month() == d2.Month() && d1.Day() == d2.Day()
}

func handleUseGiftCode(ctx *Context) (any, error) {
	return okResp(map[string]any{"rewards": []any{}}), nil
}
