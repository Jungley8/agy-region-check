package regions

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed regions.json
var embedded []byte

type Table struct {
	Source    string            `json:"source"`
	Updated   string            `json:"updated"`
	Countries []string          `json:"countries"`
	Names     map[string]string `json:"names"`
	set       map[string]struct{}
}

func Load() (*Table, error) {
	var t Table
	if err := json.Unmarshal(embedded, &t); err != nil {
		return nil, err
	}
	t.set = make(map[string]struct{}, len(t.Countries))
	for _, code := range t.Countries {
		t.set[Normalize(code)] = struct{}{}
	}
	return &t, nil
}

func Normalize(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

func (t *Table) Supported(code string) bool {
	_, ok := t.set[Normalize(code)]
	return ok
}

func (t *Table) Name(code string) string {
	code = Normalize(code)
	if name, ok := t.Names[code]; ok {
		return name
	}
	return code
}
