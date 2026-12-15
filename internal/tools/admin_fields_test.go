package tools

import (
	"context"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// The arguments are checked on every OS before the log is read.
func TestLogQueryFieldAndGrepArguments(t *testing.T) {
	d := &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()}
	for name, in := range map[string]LogQueryInput{
		"empty field name": {Fields: []string{"_COMM", ""}},
		"too many fields":  {Fields: make([]string, maxLogFields+1)},
		"bad grep":         {Grep: "(", CaseSensitive: true},
	} {
		if name == "too many fields" {
			for i := range in.Fields {
				in.Fields[i] = "F" + strings.Repeat("x", i%7) + string(rune('a'+i%26))
			}
		}
		if _, _, err := d.logQuery(context.Background(), nil, in); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestNewFieldSet(t *testing.T) {
	if fs, err := newFieldSet(nil); fs != nil || err != nil {
		t.Errorf("no fields: %v, %v", fs, err)
	}
	fs, err := newFieldSet([]string{"_COMM", "*"})
	if err != nil || !fs.all || !fs.named("_COMM") || fs.named("_EXE") {
		t.Errorf("%+v, %v", fs, err)
	}
	var none *fieldSet
	if none.named("x") {
		t.Error("a nil set names nothing")
	}
}
