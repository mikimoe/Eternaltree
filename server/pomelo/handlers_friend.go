package pomelo

import (
	"encoding/json"
	"log/slog"

	"eternaltree-ps/store"
)

func RegisterFriendHandlers(r *Router, st *store.Store) {
	r.Register(R_logic_friend_getFriendList, handleGetFriendList(st))
	r.Register(R_logic_friend_getBlacklist, handleGetBlacklist(st))
	r.Register(R_logic_friend_getFriendRequest, handleGetFriendRequest(st))
	r.Register(R_logic_friend_getStrangerList, handleGetStrangerList)
	r.Register(R_logic_friend_getOtherPlayerInfo, handleGetOtherPlayerInfo)
	r.Register(R_logic_friend_getPlayerCurrentDeck, handleGetPlayerCurrentDeck)
	r.Register(R_logic_friend_getPlayerMessage, handleGetPlayerMessage(st))
	r.Register(R_logic_friend_getPlayerSummonSupport, handleGetPlayerSummonSupport)
	r.Register(R_logic_friend_sendFriendRequest, handleSendFriendRequest(st))
	r.Register(R_logic_friend_handleFriendRequest, handleHandleFriendRequest(st))
	r.Register(R_logic_friend_delFriend, handleDelFriend(st))
	r.Register(R_logic_friend_setFriendRemark, handleSetFriendRemark(st))
	r.Register(R_logic_friend_sendBlacklistRequest, handleSendBlacklistRequest(st))
	r.Register(R_logic_friend_delBlacklist, handleDelBlacklist(st))
	r.Register(R_logic_friend_sendaMessage, handleSendaMessage(st))
	r.Register(R_logic_friend_deleteaMessage, handleDeleteaMessage(st))
}

func handleGetFriendList(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		friends, err := st.GetFriends(ctx.UID)
		if err != nil {
			return errResp(), nil
		}
		list := make([]any, 0, len(friends))
		for _, f := range friends {
			list = append(list, map[string]any{
				"friendUid": uint(f.FriendUID),
				"remark":    f.Remark,
				"addTime":   int(f.AddTime),
			})
		}
		return okResp(map[string]any{"friends": list}), nil
	}
}

func handleGetBlacklist(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		bl, err := st.GetBlacklist(ctx.UID)
		if err != nil {
			return errResp(), nil
		}
		list := make([]any, 0, len(bl))
		for _, f := range bl {
			list = append(list, map[string]any{
				"targetUid": uint(f.FriendUID),
				"addTime":   int(f.AddTime),
			})
		}
		return okResp(map[string]any{"blacklist": list}), nil
	}
}

func handleGetFriendRequest(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		reqs, err := st.GetFriendRequests(ctx.UID)
		if err != nil {
			slog.Warn("getFriendRequest", "err", err)
			return okResp(map[string]any{"requests": []any{}}), nil
		}
		list := make([]any, 0, len(reqs))
		for _, r := range reqs {
			list = append(list, map[string]any{
				"uid":       uint(r.UID),
				"targetUid": uint(r.TargetUID),
				"message":   r.Message,
				"createdAt": int(r.CreatedAt),
			})
		}
		return okResp(map[string]any{"requests": list}), nil
	}
}

func handleGetStrangerList(ctx *Context) (any, error) {
	return okResp(map[string]any{"strangers": []any{}}), nil
}

func handleGetOtherPlayerInfo(ctx *Context) (any, error) {
	return okResp(map[string]any{"playerInfo": map[string]any{}}), nil
}

func handleGetPlayerCurrentDeck(ctx *Context) (any, error) {
	return okResp(map[string]any{"deck": map[string]any{}}), nil
}

func handleGetPlayerMessage(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			PeerUID uint `json:"peerUid"`
			Limit   int  `json:"limit"`
		}
		if len(ctx.Msg.Body) > 0 {
			_ = json.Unmarshal(ctx.Msg.Body, &req)
		}
		if req.PeerUID == 0 {
			return okResp(map[string]any{"messages": []any{}}), nil
		}
		msgs, err := st.GetChatHistory(ctx.UID, int64(req.PeerUID), req.Limit)
		if err != nil {
			slog.Warn("getPlayerMessage", "err", err)
			return okResp(map[string]any{"messages": []any{}}), nil
		}
		list := make([]any, 0, len(msgs))
		for _, m := range msgs {
			list = append(list, map[string]any{
				"messageId": uint(m.ID),
				"fromUid":   uint(m.FromUID),
				"toUid":     uint(m.ToUID),
				"content":   m.Content,
				"createdAt": int(m.CreatedAt),
			})
		}
		return okResp(map[string]any{"messages": list}), nil
	}
}

func handleGetPlayerSummonSupport(ctx *Context) (any, error) {
	return okResp(map[string]any{"summons": []any{}}), nil
}

func handleSendFriendRequest(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			TargetUID uint   `json:"targetUid"`
			Message   string `json:"message"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if req.TargetUID == 0 {
			return errResp(), nil
		}
		if err := st.SendFriendRequest(ctx.UID, int64(req.TargetUID), req.Message); err != nil {
			slog.Warn("sendFriendRequest", "err", err)
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleHandleFriendRequest(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			TargetUID uint `json:"targetUid"`
			Accept    bool `json:"accept"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if req.Accept {
			if err := st.AcceptFriendRequest(ctx.UID, int64(req.TargetUID)); err != nil {
				return errResp(), nil
			}
		} else {
			if err := st.RejectFriendRequest(ctx.UID, int64(req.TargetUID)); err != nil {
				return errResp(), nil
			}
		}
		return emptyResp(), nil
	}
}

func handleDelFriend(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			FriendUID uint `json:"friendUid"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if err := st.DeleteFriend(ctx.UID, int64(req.FriendUID)); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleSetFriendRemark(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			FriendUID uint   `json:"friendUid"`
			Remark    string `json:"remark"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if err := st.SetFriendRemark(ctx.UID, int64(req.FriendUID), req.Remark); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleSendBlacklistRequest(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			TargetUID uint `json:"targetUid"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if err := st.AddBlacklist(ctx.UID, int64(req.TargetUID)); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleDelBlacklist(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			TargetUID uint `json:"targetUid"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if err := st.DeleteBlacklist(ctx.UID, int64(req.TargetUID)); err != nil {
			return errResp(), nil
		}
		return emptyResp(), nil
	}
}

func handleSendaMessage(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			TargetUID uint   `json:"targetUid"`
			Content   string `json:"content"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if req.TargetUID == 0 || req.Content == "" {
			return errResp(), nil
		}
		msg, err := st.SaveChatMessage(ctx.UID, int64(req.TargetUID), req.Content)
		if err != nil {
			slog.Warn("sendaMessage", "err", err)
			return errResp(), nil
		}
		ctx.PushToUser(int64(req.TargetUID), "recvPrivateMessage", map[string]any{
			"messageId": uint(msg.ID),
			"fromUid":   uint(ctx.UID),
			"content":   req.Content,
			"createdAt": int(msg.CreatedAt),
		})
		return okResp(map[string]any{"messageId": uint(msg.ID)}), nil
	}
}

func handleDeleteaMessage(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			MessageID uint `json:"messageId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		st.DeleteChatMessage(ctx.UID, int64(req.MessageID))
		return emptyResp(), nil
	}
}
