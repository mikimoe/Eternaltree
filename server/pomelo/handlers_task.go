package pomelo

import (
	"encoding/json"

	"eternaltree-ps/store"
)

func RegisterTaskHandlers(r *Router, st *store.Store) {
	r.Register(R_task_task_fixLoginCond, handleFixLoginCond(st))
	r.Register(R_task_task_takeTaskAward, handleTakeTaskAward(st))
	r.Register(R_task_task_takeTaskAwards, handleTakeTaskAwards(st))
}

func handleFixLoginCond(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		return okResp(map[string]any{"tasks": []any{}}), nil
	}
}

func handleTakeTaskAward(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			TaskID uint `json:"taskId"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		if err := st.TakeTaskAward(ctx.UID, int64(req.TaskID)); err != nil {
			return errResp(), nil
		}
		pushTaskListUpdate(ctx, st, ctx.UID)
		return okResp(map[string]any{"rewards": []any{}}), nil
	}
}

func handleTakeTaskAwards(st *store.Store) HandlerFunc {
	return func(ctx *Context) (any, error) {
		var req struct {
			TaskIDs []uint `json:"taskIds"`
		}
		if err := json.Unmarshal(ctx.Msg.Body, &req); err != nil {
			return errResp(), nil
		}
		for _, id := range req.TaskIDs {
			st.TakeTaskAward(ctx.UID, int64(id))
		}
		pushTaskListUpdate(ctx, st, ctx.UID)
		return okResp(map[string]any{"rewards": []any{}}), nil
	}
}

func pushTaskListUpdate(ctx *Context, st *store.Store, uid int64) {
	tasks, err := st.GetTasks(uid)
	if err != nil {
		return
	}
	list := make([]map[string]any, 0, len(tasks))
	for _, t := range tasks {
		list = append(list, map[string]any{
			"taskId":   uint(t.TaskID),
			"status":   uint(t.Status),
			"progress": uint(t.Progress),
			"takeFlag": uint(t.TakeFlag),
		})
	}
	ctx.Push("sendTaskList", map[string]any{"tasks": list})
}
