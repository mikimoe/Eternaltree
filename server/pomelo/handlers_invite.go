package pomelo

func RegisterInviteHandlers(r *Router) {
	r.Register(R_logic_inviteCode_getInviteInfo, handleGetInviteInfo)
	r.Register(R_logic_inviteCode_getInviteReward, handleGetInviteReward)
	r.Register(R_logic_inviteCode_useInviteCode, handleUseInviteCode)
}

func handleGetInviteInfo(ctx *Context) (any, error) {
	return okResp(map[string]any{
		"inviteCode":   "",
		"inviteCount":  uint(0),
		"inviteReward": []any{},
	}), nil
}

func handleGetInviteReward(ctx *Context) (any, error) {
	return okResp(map[string]any{"rewards": []any{}}), nil
}

func handleUseInviteCode(ctx *Context) (any, error) {
	return okResp(map[string]any{"rewards": []any{}}), nil
}

