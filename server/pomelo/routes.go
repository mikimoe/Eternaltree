package pomelo

import (
	"encoding/json"
	"log/slog"
	"sync"
)

type Context struct {
	Msg  *Message
	UID  int64
	push func(route string, body []byte)
}

func (c *Context) Push(route string, v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	c.push(route, body)
	return nil
}

func (c *Context) PushToUser(uid int64, route string, v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return globalOnline.PushToUser(uid, route, body)
}

func (c *Context) PushToUsers(uids []int64, route string, v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	globalOnline.PushToUsers(uids, route, body)
	return nil
}

type HandlerFunc func(ctx *Context) (any, error)

type Router struct {
	mu     sync.RWMutex
	routes map[string]HandlerFunc
}

func NewRouter() *Router {
	return &Router{routes: make(map[string]HandlerFunc)}
}

func (r *Router) Register(route string, h HandlerFunc) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.routes[route] = h
}

func (r *Router) Handle(ctx *Context) (any, error) {
	r.mu.RLock()
	h, ok := r.routes[ctx.Msg.Route]
	r.mu.RUnlock()
	if ok {
		return h(ctx)
	}
	slog.Warn("unregistered route", "route", ctx.Msg.Route, "msgId", ctx.Msg.ID, "bodyLen", len(ctx.Msg.Body))
	return map[string]any{"code": 200}, nil
}
