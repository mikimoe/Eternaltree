package config

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
)

type Table struct {
	Name      string
	Entries   map[string]map[string]any
	Singleton map[string]any
}

func (t *Table) IsSingleton() bool {
	return t.Singleton != nil
}

func (t *Table) Len() int {
	if t.Singleton != nil {
		return 1
	}
	return len(t.Entries)
}

type Tables struct {
	tables map[string]*Table
}

func LoadTables(dir string) (*Tables, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, fmt.Errorf("glob %s: %w", dir, err)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no json files in %s", dir)
	}
	t := &Tables{tables: make(map[string]*Table, len(files))}
	for _, f := range files {
		name := filepath.Base(f)
		name = name[:len(name)-len(filepath.Ext(name))]
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		var raw map[string]any
		if err := json.Unmarshal(data, &raw); err != nil {
			slog.Warn("skip non-object config", "file", name, "err", err)
			continue
		}
		t.tables[name] = parseTable(name, raw)
	}
	slog.Info("config tables loaded", "count", len(t.tables), "dir", dir)
	return t, nil
}

func parseTable(name string, raw map[string]any) *Table {
	tbl := &Table{Name: name, Entries: map[string]map[string]any{}}
	allMap := true
	for _, v := range raw {
		if _, ok := v.(map[string]any); !ok {
			allMap = false
			break
		}
	}
	if allMap && len(raw) > 0 {
		for k, v := range raw {
			tbl.Entries[k] = v.(map[string]any)
		}
	} else {
		tbl.Singleton = raw
	}
	return tbl
}

func (t *Tables) Get(name string) *Table {
	return t.tables[name]
}

func (t *Tables) GetEntry(table, id string) map[string]any {
	if tbl := t.tables[table]; tbl != nil {
		return tbl.Entries[id]
	}
	return nil
}

func (t *Tables) Names() []string {
	names := make([]string, 0, len(t.tables))
	for n := range t.tables {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
