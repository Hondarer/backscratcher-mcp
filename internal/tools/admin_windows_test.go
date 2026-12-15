package tools

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

func TestEventQuery(t *testing.T) {
	q, err := eventQuery(LogQueryInput{Priority: "error", Unit: "O'Brien", EventID: 7036}, "")
	if err != nil {
		t.Fatal(err)
	}
	if want := "*[System[(Level=1 or Level=2) and Provider[@Name='OBrien'] and EventID=7036]]"; q != want {
		t.Errorf("query = %s, want %s", q, want)
	}
	if q, _ := eventQuery(LogQueryInput{}, ""); q != "*" {
		t.Errorf("empty query = %s", q)
	}
	if _, err := eventQuery(LogQueryInput{Priority: "loud"}, ""); err == nil {
		t.Error("unknown priority should be rejected")
	}
}

func TestEventQueryBeforeRecordID(t *testing.T) {
	q, err := eventQuery(LogQueryInput{EventID: 7}, "1234")
	if err != nil {
		t.Fatal(err)
	}
	if want := "*[System[EventRecordID<1234 and EventID=7]]"; q != want {
		t.Errorf("query = %s, want %s", q, want)
	}
}

func TestParseEventsCursorIsRecordID(t *testing.T) {
	xml := `<Events><Event><System><Provider Name="P"/><EventID>1</EventID><EventRecordID>42</EventRecordID><Level>4</Level></System></Event>` +
		`<Event><System><Provider Name="P"/><EventID>2</EventID><EventRecordID>41</EventRecordID><Level>4</Level></System></Event></Events>`
	entries, last, err := parseEvents(xml)
	if err != nil || len(entries) != 2 || entries[0].cursor != "42" || entries[1].cursor != "41" || last != "41" {
		t.Errorf("%+v, %q, %v", entries, last, err)
	}
}

func TestLogQueryCursorRejectsNonNumeric(t *testing.T) {
	d := &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()}
	_, _, err := d.logQuery(context.Background(), nil, LogQueryInput{MaxEntries: 1, Cursor: "1 or 1=1"})
	if err == nil || !strings.Contains(err.Error(), "cursor") {
		t.Errorf("a cursor that is not an EventRecordID must be rejected: %v", err)
	}
}

// next_cursor of the System log continues below the oldest returned event.
func TestLogQueryCursorContinuesWindows(t *testing.T) {
	d := &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()}
	_, first, err := d.logQuery(context.Background(), nil, LogQueryInput{MaxEntries: 2})
	if err != nil || first.NextCursor == "" {
		t.Skipf("the System log has no older events to continue: %+v, %v", first, err)
	}
	firstID, err := strconv.ParseUint(first.NextCursor, 10, 64)
	if err != nil {
		t.Fatalf("next_cursor %q is not a record ID", first.NextCursor)
	}
	_, second, err := d.logQuery(context.Background(), nil, LogQueryInput{MaxEntries: 2, Cursor: first.NextCursor})
	if err != nil {
		t.Fatal(err)
	}
	if second.NextCursor != "" {
		if id, _ := strconv.ParseUint(second.NextCursor, 10, 64); id >= firstID {
			t.Errorf("second page cursor %d is not older than %d", id, firstID)
		}
	}
	if len(second.Entries) == 0 {
		t.Error("no events below the cursor")
	}
}
