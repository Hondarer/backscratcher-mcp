package server

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows/registry"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// reg_read pages long listings within the output limit and cuts values longer than half of it.
func TestRegReadFitsTheOutputLimit(t *testing.T) {
	path := fmt.Sprintf(`Software\backscratcher-test-%d-%d`, os.Getpid(), time.Now().UnixNano())
	k, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.ALL_ACCESS)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { k.Close(); registry.DeleteKey(registry.CURRENT_USER, path) })
	const n = 300
	for i := range n {
		if err := k.SetDWordValue(fmt.Sprintf("%04d-%s", i, strings.Repeat("v", 60)), uint32(i)); err != nil {
			t.Fatal(err)
		}
	}
	big := strings.Repeat("é", 6000) // 12000 bytes in UTF-8
	k.SetStringValue("big-sz", big)
	k.SetBinaryValue("big-bin", make([]byte, 12000))
	k.SetStringsValue("big-multi", []string{strings.Repeat("a", 3000), strings.Repeat("b", 3000), "c"})

	cs := connectSmallOutput(t)
	key := `HKCU\` + path
	pages, all := pageAll(t, cs, "reg_read", map[string]any{"key": key}, field("values"))
	if len(pages) < 2 || len(all) != n+3 {
		t.Fatalf("%d pages, %d values; want several pages and %d values", len(pages), len(all), n+3)
	}
	type value struct {
		Data          json.RawMessage `json:"data"`
		DataTruncated bool            `json:"data_truncated"`
	}
	read := func(name string) value {
		out := testutil.Call[struct {
			Values []value `json:"values"`
		}](t, cs, "reg_read", map[string]any{"key": key, "value": name})
		if len(out.Values) != 1 {
			t.Fatalf("%s: %+v", name, out)
		}
		return out.Values[0]
	}
	half := smallOutput / 2
	var s string
	if v := read("big-sz"); json.Unmarshal(v.Data, &s) != nil || !v.DataTruncated || len(s) > half || !strings.HasPrefix(big, s) {
		t.Errorf("big-sz: %d bytes, truncated %v", len(s), v.DataTruncated)
	}
	var b64 string
	if v := read("big-bin"); json.Unmarshal(v.Data, &b64) != nil || !v.DataTruncated || len(b64) > half {
		t.Errorf("big-bin: %d base64 bytes, truncated %v", len(b64), v.DataTruncated)
	} else if raw, err := base64.StdEncoding.DecodeString(b64); err != nil || len(raw) != half/4*3 {
		t.Errorf("big-bin: %d bytes, %v", len(raw), err)
	}
	var ss []string
	if v := read("big-multi"); json.Unmarshal(v.Data, &ss) != nil || !v.DataTruncated || len(ss) != 1 {
		t.Errorf("big-multi: %d strings, truncated %v", len(ss), v.DataTruncated)
	}
	var small json.Number
	if v := read(fmt.Sprintf("%04d-%s", 7, strings.Repeat("v", 60))); json.Unmarshal(v.Data, &small) != nil || small != "7" || v.DataTruncated {
		t.Errorf("small value: %s, truncated %v", v.Data, v.DataTruncated)
	}
}
