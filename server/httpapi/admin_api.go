package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"eternaltree-ps/config"
)

type tableSummary struct {
	Name    string `json:"name"`
	Entries int    `json:"entries"`
	Single  bool   `json:"single"`
}

func (s *Server) listTables(w http.ResponseWriter, r *http.Request) {
	names := s.tables.Names()
	out := make([]tableSummary, 0, len(names))
	for _, n := range names {
		t := s.tables.Get(n)
		out = append(out, tableSummary{
			Name:    n,
			Entries: t.Len(),
			Single:  t.IsSingleton(),
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) getTable(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	t := s.tables.Get(name)
	if t == nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "table not found"})
		return
	}

	named := r.URL.Query().Has("named")

	if id := r.URL.Query().Get("id"); id != "" {
		if t.IsSingleton() {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "singleton table has no id"})
			return
		}
		entry := t.Entries[id]
		if entry == nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "entry not found"})
			return
		}
		writeJSON(w, http.StatusOK, resolveNames(t, entry, named))
		return
	}

	limit := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}

	if t.IsSingleton() {
		writeJSON(w, http.StatusOK, resolveNames(t, t.Singleton, named))
		return
	}

	if limit > 0 && limit < len(t.Entries) {
		sample := make(map[string]any, limit)
		i := 0
		for k, v := range t.Entries {
			if i >= limit {
				break
			}
			sample[k] = resolveNames(t, v, named)
			i++
		}
		writeJSON(w, http.StatusOK, sample)
		return
	}

	out := make(map[string]any, len(t.Entries))
	for k, v := range t.Entries {
		out[k] = resolveNames(t, v, named)
	}
	writeJSON(w, http.StatusOK, out)
}

func resolveNames(t *config.Table, entry map[string]any, named bool) any {
	if !named {
		return entry
	}
	out := make(map[string]any, len(entry))
	for k, v := range entry {
		out[t.FieldName(k)] = v
	}
	return out
}

func (s *Server) sendMail(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UIDs        []int64 `json:"uids"`
		MailType    int     `json:"mailType"`
		Title       string  `json:"title"`
		Content     string  `json:"content"`
		Attachments []struct {
			AttachID int `json:"attachId"`
			ConfigID int `json:"configId"`
			Num      int `json:"num"`
		} `json:"attachments"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
		return
	}
	if len(req.UIDs) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "uids required"})
		return
	}
	attJSON, _ := json.Marshal(req.Attachments)
	mailID := time.Now().UnixNano()
	sent, err := s.store.SendBatchMail(req.UIDs, mailID, req.MailType, req.Title, req.Content, string(attJSON))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sent": sent, "mailId": mailID})
}
