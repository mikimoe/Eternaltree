package pomelo

import (
	"encoding/json"
	"log/slog"

	"eternaltree-ps/store"
)

func RegisterManufactureHandlers(r *Router, st *store.Store) {
	r.Register(R_logic_manufacture_manufactureWeapon, handleManufactureWeapon(st))
	r.Register(R_logic_manufacture_startManufactureChip, handleStartManufactureChip(st))
	r.Register(R_logic_manufacture_chipManufactureCommit, handleChipManufactureCommit(st))
	r.Register(R_logic_manufacture_decomposeChips, handleDecomposeChips)
	r.Register(R_logic_manufacture_sellChips, handleSellChips)
	r.Register(R_logic_manufacture_recycle, handleRecycle)
	r.Register(R_logic_manufacture_unlockManufactureSlot, handleUnlockManufactureSlot(st))
}

func handleManufactureWeapon(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			RecipeID uint `json:"recipeId"`
			Slot     uint `json:"slot"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if req.Slot == 0 {
			req.Slot = 1
		}
		if err := st.StartManufacture(ctx.UID, int(req.Slot), int(req.RecipeID), 3600); err != nil {
			return errResp(), nil
		}
		return okResp(map[string]any{"slot": req.Slot, "recipeId": req.RecipeID}), nil
	}
}

func handleStartManufactureChip(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			RecipeID uint `json:"recipeId"`
			Slot     uint `json:"slot"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if req.Slot == 0 {
			req.Slot = 1
		}
		if err := st.StartManufacture(ctx.UID, int(req.Slot), int(req.RecipeID), 1800); err != nil {
			return errResp(), nil
		}
		return okResp(map[string]any{"slot": req.Slot, "recipeId": req.RecipeID}), nil
	}
}

func handleChipManufactureCommit(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			Slot uint `json:"slot"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		m, err := st.CommitManufacture(ctx.UID, int(req.Slot))
		if err != nil {
			slog.Warn("chipManufactureCommit", "uid", ctx.UID, "slot", req.Slot, "err", err)
			return errResp(), nil
		}
		return okResp(map[string]any{
			"slot":     uint(m.Slot),
			"recipeId": uint(m.RecipeID),
		}), nil
	}
}

func handleDecomposeChips(ctx *Context) (any, error) {
	return okResp(map[string]any{"rewards": []any{}}), nil
}

func handleSellChips(ctx *Context) (any, error) {
	return okResp(map[string]any{"rewards": []any{}}), nil
}

func handleRecycle(ctx *Context) (any, error) {
	return okResp(map[string]any{"rewards": []any{}}), nil
}

func handleUnlockManufactureSlot(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			Slot uint `json:"slot"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if err := st.UnlockManufactureSlot(ctx.UID, int(req.Slot)); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}
