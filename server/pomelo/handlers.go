package pomelo

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"eternaltree-ps/config"
	"eternaltree-ps/store"
)

func RegisterHandlers(r *Router, st *store.Store, t *config.Tables) {
	r.Register(R_connector_entry_login, handleLogin(st))
	r.Register(R_connector_entry_createRole, handleCreateRole(st, t))
	r.Register(R_connector_entry_getRole, handleGetRole(st))
	r.Register(R_logic_logic_enterGame, handleEnterGame(st, t))

	RegisterPlayerHandlers(r, st, t)
	RegisterCharacterHandlers(r, st, t)
	RegisterWeaponHandlers(r, st, t)
	RegisterSummonHandlers(r, st, t)
	RegisterCoreHandlers(r, st, t)
	RegisterDeckHandlers(r, st)
	RegisterStoreHandlers(r, st, t)
	RegisterGachaHandlers(r, st, t)
	RegisterSignHandlers(r, st)
	RegisterInviteHandlers(r)
	RegisterManufactureHandlers(r, st)
	RegisterTaskHandlers(r, st)
	RegisterMailHandlers(r, st)
	RegisterFriendHandlers(r, st)
	RegisterMiscHandlers(r, st, t)
	RegisterGuildHandlers(r, st)
	RegisterMultiRaidHandlers(r, st, t)

	RegisterRaidHandlers(r, st, t)
	RegisterRaidExtraHandlers(r, st, t)
	RegisterExpeditionHandlers(r, st)
	RegisterRelicHandlers(r, st)
	RegisterRemainsHandlers(r, st)
}

func okResp(data map[string]any) map[string]any {
	resp := map[string]any{"code": uint(200), "errMsg": uint(0)}
	for k, v := range data {
		resp[k] = v
	}
	return resp
}

func errResp() map[string]any {
	return map[string]any{"code": uint(500), "errMsg": uint(1)}
}

func authErr() map[string]any {
	return map[string]any{"code": uint(401), "errMsg": uint(1)}
}

func emptyResp() map[string]any {
	return map[string]any{"code": uint(200), "errMsg": uint(0)}
}

func handleLogin(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			UID       string `json:"uid"`
			OpCode    uint   `json:"opCode"`
			AccessKey string `json:"access_key"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return map[string]any{"code": uint(500), "errMsg": uint(1)}, nil
		}
		if req.UID == "" {
			return map[string]any{"code": uint(401), "errMsg": uint(1)}, nil
		}

		var userID int64
		if req.AccessKey != "" {
			tok, err := st.GetToken(req.AccessKey)
			if err == nil && tok != nil {
				userID = tok.UID
			}
		}
		if userID == 0 {
			account := "steam_" + req.UID
			u, err := st.FindOrCreateUser(account)
			if err != nil {
				slog.Error("pomelo login find-or-create", "account", account, "err", err)
				return map[string]any{"code": uint(500), "errMsg": uint(1)}, nil
			}
			userID = u.ID
		}

		role, err := st.GetPlayerRole(userID)
		if err != nil {
			slog.Error("pomelo login get role", "uid", userID, "err", err)
			return map[string]any{"code": uint(500), "errMsg": uint(1)}, nil
		}

		ctx.UID = userID
		createFlg := uint(0)
		if role == nil {
			createFlg = 1
		}
		slog.Info("pomelo login", "uid", userID, "createFlg", createFlg)
		return map[string]any{
			"code":      uint(200),
			"errMsg":    uint(0),
			"createFlg": createFlg,
		}, nil
	}
}

func handleCreateRole(st *store.Store, t *config.Tables) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			RoleName string `json:"roleName"`
			Sex      uint   `json:"sex"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return map[string]any{"code": uint(500), "errMsg": uint(1)}, nil
		}
		if ctx.UID == 0 {
			return map[string]any{"code": uint(401), "errMsg": uint(1)}, nil
		}

		roleName := fmt.Sprintf("Moli%d", ctx.UID)
		cfg := buildInitConfig(t)
		if err := st.InitNewPlayer(ctx.UID, int(req.Sex), roleName, cfg); err != nil {
			slog.Error("pomelo createRole init", "uid", ctx.UID, "err", err)
			return map[string]any{"code": uint(500), "errMsg": uint(1)}, nil
		}
		slog.Info("pomelo createRole", "uid", ctx.UID, "name", roleName, "sex", req.Sex)
		return map[string]any{"code": uint(200), "errMsg": uint(0)}, nil
	}
}

func handleGetRole(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		if ctx.UID == 0 {
			return map[string]any{"code": uint(401), "errMsg": uint(1)}, nil
		}
		role, err := st.GetPlayerRole(ctx.UID)
		if err != nil {
			slog.Error("pomelo getRole", "uid", ctx.UID, "err", err)
			return map[string]any{"code": uint(500), "errMsg": uint(1)}, nil
		}
		if role == nil {
			return map[string]any{"code": uint(404), "errMsg": uint(1)}, nil
		}
		return okResp(map[string]any{
			"role": map[string]any{
				"playerId":       uint(role.PlayerID),
				"exp":            uint(role.Exp),
				"sex":            uint(role.Sex),
				"roleName":       role.RoleName,
				"currentDeckId":  uint(role.CurrentDeckID),
				"gold":           role.Gold,
				"gem":            role.Gem,
				"ap":             uint(role.AP),
				"bp":             uint(role.BP),
				"apRecoverTime":  int(role.APRecoverTime),
				"bpRecoverTime":  int(role.BPRecoverTime),
				"gemUnlockSlots": []any{},
				"currentIconId":  uint(role.CurrentIconID),
				"introduction":   role.Introduction,
				"favoriteChars":  []any{},
				"rg":             role.RG,
				"tp":             uint(role.TP),
				"tpRecoverTime":  uint(role.TPRecoverTime),
				"currentHeadId":  uint(role.CurrentHeadID),
				"roleCreateTime": int(role.RoleCreateTime),
				"currentTitleId": int(role.CurrentTitleID),
				"legendRank":     uint(role.LegendRank),
				"legendRankExp":  uint(role.LegendRankExp),
				"op":             uint(role.Op),
			},
		}), nil
	}
}

func handleEnterGame(st *store.Store, t *config.Tables) HandlerFunc {
	return func(ctx *Context) (any, error) {
		if ctx.UID == 0 {
			return map[string]any{"code": uint(401), "errMsg": uint(1)}, nil
		}
		slog.Info("pomelo enterGame", "uid", ctx.UID)
		if exp, lr, lrexp := buildMaxPlayerLevel(t); exp > 0 {
			if err := st.EnsureMaxPlayerLevel(ctx.UID, exp, lr, lrexp); err != nil {
				slog.Warn("ensure max player level", "uid", ctx.UID, "err", err)
			}
		}
		defs := buildAllCharDefs(t)
		if err := st.EnsureAllCharacters(ctx.UID, defs); err != nil {
			slog.Warn("ensure all characters", "uid", ctx.UID, "err", err)
		}
		if wdefs := buildAllWeaponDefs(t); len(wdefs) > 0 {
			if err := st.EnsureAllWeapons(ctx.UID, wdefs); err != nil {
				slog.Warn("ensure all weapons", "uid", ctx.UID, "err", err)
			}
		}
		if sdefs := buildAllSummonDefs(t); len(sdefs) > 0 {
			if err := st.EnsureAllSummons(ctx.UID, sdefs); err != nil {
				slog.Warn("ensure all summons", "uid", ctx.UID, "err", err)
			}
		}
		if itemIDs := buildAllItemIDs(t); len(itemIDs) > 0 {
			if err := st.EnsureAllItems(ctx.UID, itemIDs, 9999); err != nil {
				slog.Warn("ensure all items", "uid", ctx.UID, "err", err)
			}
		}
		if stageIDs := buildAllBattleStageIDs(t); len(stageIDs) > 0 {
			if err := st.EnsureAllBattleProgress(ctx.UID, stageIDs); err != nil {
				slog.Warn("ensure battle progress", "uid", ctx.UID, "err", err)
			}
		}
		pushAllData(ctx, st, ctx.UID, t)
		return map[string]any{"code": uint(200), "errMsg": uint(0)}, nil
	}
}

func buildAllCharDefs(t *config.Tables) []store.CharDef {
	tbl := t.Get("Character")
	if tbl == nil {
		return nil
	}
	defs := make([]store.CharDef, 0, len(tbl.Entries))
	for id, e := range tbl.Entries {
		cid, err := strconv.Atoi(id)
		if err != nil {
			continue
		}
		defs = append(defs, store.CharDef{
			ID:       cid,
			MaxLevel: tableInt(e, "12"),
			MaxStage: tableInt(e, "13"),
			MaxTrust: tableInt(e, "36"),
			SkinID:   tableInt(e, "32"),
		})
	}
	return defs
}

func buildAllWeaponDefs(t *config.Tables) []store.WeaponDef {
	tbl := t.Get("WeaponConfig")
	if tbl == nil {
		return nil
	}
	defs := make([]store.WeaponDef, 0, len(tbl.Entries))
	for id, e := range tbl.Entries {
		wid, err := strconv.Atoi(id)
		if err != nil {
			continue
		}
		defs = append(defs, store.WeaponDef{
			ID:       wid,
			MaxLevel: tableInt(e, "10"),
			MaxStage: tableInt(e, "12"),
			MaxSklv:  tableInt(e, "11"),
		})
	}
	return defs
}

func buildAllSummonDefs(t *config.Tables) []store.SummonDef {
	tbl := t.Get("Summons")
	if tbl == nil {
		return nil
	}
	defs := make([]store.SummonDef, 0, len(tbl.Entries))
	for id, e := range tbl.Entries {
		sid, err := strconv.Atoi(id)
		if err != nil {
			continue
		}
		defs = append(defs, store.SummonDef{
			ID:       sid,
			MaxStage: tableInt(e, "5"),
		})
	}
	return defs
}

func buildAllItemIDs(t *config.Tables) []int {
	tbl := t.Get("Item")
	if tbl == nil {
		return nil
	}
	out := make([]int, 0, len(tbl.Entries))
	for id := range tbl.Entries {
		if n, err := strconv.Atoi(id); err == nil {
			out = append(out, n)
		}
	}
	return out
}

func buildAllBattleStageIDs(t *config.Tables) []int {
	tbl := t.Get("Client_BattleStage")
	if tbl == nil {
		return nil
	}
	out := make([]int, 0, len(tbl.Entries))
	for id := range tbl.Entries {
		if n, err := strconv.Atoi(id); err == nil {
			out = append(out, n)
		}
	}
	return out
}

func buildMaxPlayerLevel(t *config.Tables) (exp int, legendRank int, legendRankExp int) {
	tbl := t.Get("PlayerLevelConfig")
	if tbl == nil {
		return 0, 0, 0
	}
	for id, entry := range tbl.Entries {
		n, err := strconv.Atoi(id)
		if err != nil || n >= 150 {
			continue
		}
		exp += tableInt(entry, "2")
	}
	return exp, 999, 99900000
}

func buildInitConfig(t *config.Tables) store.InitConfig {
	return store.InitConfig{
		InitialCharacter: globalConfigInt(t, "130"),
		InitialSkinID:    characterSkinID(t, globalConfigInt(t, "130")),
		InitialSummon:    globalConfigInt(t, "41"),
		DefaultDeckID:    globalConfigInt(t, "111"),
		DefaultFormation: globalConfigInt(t, "111"),
		GoldItemID:       globalConfigInt(t, "128"),
		GemItemID:        globalConfigInt(t, "129"),
		InitGold:         100000,
		InitGem:          10000,
	}
}

func globalConfigInt(t *config.Tables, field string) int {
	g := t.Get("GlobalConfig")
	if g == nil || g.Singleton == nil {
		return 0
	}
	v, ok := g.Singleton[field]
	if !ok {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case string:
		var i int
		fmt.Sscanf(n, "%d", &i)
		return i
	}
	return 0
}

func characterSkinID(t *config.Tables, charID int) int {
	entry := t.GetEntry("Character", fmt.Sprintf("%d", charID))
	if entry == nil {
		return charID
	}
	v, ok := entry["32"]
	if !ok {
		return charID
	}
	if f, ok := v.(float64); ok {
		return int(f)
	}
	return charID
}

var pushTime = func() int64 { return time.Now().Unix() }
