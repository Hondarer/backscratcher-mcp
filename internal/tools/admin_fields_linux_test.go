package tools

import (
	"context"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

const fieldsLine = `{"__CURSOR":"c1","__REALTIME_TIMESTAMP":"1700000000000000","__MONOTONIC_TIMESTAMP":"5","PRIORITY":"6",` +
	`"MESSAGE":"Hello","_COMM":"sshd","_EXE":"/usr/sbin/sshd","_BOOT_ID":"abc","CONTAINER_NAME":["a","b"],` +
	`"_CMDLINE":[115,115,104,100],"_PID":"42"}`

func TestJournalFields(t *testing.T) {
	// No fields asked: none returned.
	e, _, ok := journalEntryFields([]byte(fieldsLine), nil)
	if !ok || e.Fields != nil {
		t.Fatalf("%+v", e)
	}

	// Named fields: the ones the entry has; a missing name is left out; a binary value asked for by name is decoded.
	fs, _ := newFieldSet([]string{"_COMM", "_BOOT_ID", "_CMDLINE", "NOPE", "__CURSOR"})
	e, _, _ = journalEntryFields([]byte(fieldsLine), fs)
	want := map[string]string{"_COMM": "sshd", "_BOOT_ID": "abc", "_CMDLINE": "sshd", "__CURSOR": "c1"}
	if len(e.Fields) != len(want) {
		t.Fatalf("named: %v", e.Fields)
	}
	for k, v := range want {
		if e.Fields[k] != v {
			t.Errorf("%s = %q, want %q", k, e.Fields[k], v)
		}
	}

	// "*": everything except the cursor, the timestamps and binary values; repeated values are joined.
	fs, _ = newFieldSet([]string{"*"})
	e, _, _ = journalEntryFields([]byte(fieldsLine), fs)
	for _, name := range []string{"__CURSOR", "__REALTIME_TIMESTAMP", "__MONOTONIC_TIMESTAMP", "_CMDLINE"} {
		if _, ok := e.Fields[name]; ok {
			t.Errorf("* returned %s", name)
		}
	}
	if e.Fields["_COMM"] != "sshd" || e.Fields["MESSAGE"] != "Hello" || e.Fields["PRIORITY"] != "6" || e.Fields["CONTAINER_NAME"] != "a\nb" || e.Fields["_EXE"] != "/usr/sbin/sshd" {
		t.Errorf("*: %v", e.Fields)
	}
}

func TestLogQueryFieldsAndCaseSensitive(t *testing.T) {
	d := &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()}
	fakeJournalctl(t, "255")
	_, out, err := d.logQuery(context.Background(), nil, LogQueryInput{MaxEntries: 5, Fields: []string{"MESSAGE", "_COMM"}})
	if err != nil || len(out.Entries) != 3 || out.Entries[0].Fields["MESSAGE"] != "entry 1" || len(out.Entries[0].Fields) != 1 {
		t.Fatalf("fields: %+v, %v", out, err)
	}
	// grep is case-insensitive by default and case-sensitive on request.
	_, out, err = d.logQuery(context.Background(), nil, LogQueryInput{MaxEntries: 5, Grep: "ENTRY 2"})
	if err != nil || len(out.Entries) != 1 {
		t.Fatalf("case-insensitive: %+v, %v", out, err)
	}
	_, out, err = d.logQuery(context.Background(), nil, LogQueryInput{MaxEntries: 5, Grep: "ENTRY 2", CaseSensitive: true})
	if err != nil || len(out.Entries) != 0 {
		t.Fatalf("case-sensitive: %+v, %v", out, err)
	}
	_, out, err = d.logQuery(context.Background(), nil, LogQueryInput{MaxEntries: 5, Grep: "entry 2", CaseSensitive: true})
	if err != nil || len(out.Entries) != 1 {
		t.Fatalf("case-sensitive match: %+v, %v", out, err)
	}
}
