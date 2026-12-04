package graph

import (
	"net/http"
	"testing"
	"time"
)

func TestListEventsReadsCalendarView(t *testing.T) {
	var gotPath string
	var gotStart, gotEnd string

	client := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotStart = r.URL.Query().Get("startDateTime")
		gotEnd = r.URL.Query().Get("endDateTime")
		writeJSON(t, w, map[string]any{"value": []map[string]any{
			{"id": "occurrence-1", "subject": "Weekly 1:1"},
		}})
	})

	loc := time.FixedZone("CST", -6*3600)
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, loc)
	events, err := client.ListEvents(ListEventsOptions{Start: start, End: start.AddDate(0, 0, 1)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotPath != "/me/calendarView" {
		t.Errorf("expected path /me/calendarView, got %q", gotPath)
	}
	if gotStart != "2026-12-01T06:00:00Z" || gotEnd != "2026-12-02T06:00:00Z" {
		t.Errorf("expected window 2026-12-01T06:00:00Z to 2026-12-02T06:00:00Z, got %q to %q", gotStart, gotEnd)
	}
	if len(events) != 1 || events[0].ID != "occurrence-1" {
		t.Errorf("expected the one occurrence, got %+v", events)
	}
}

func TestListEventsNamedCalendarAndOpenEnd(t *testing.T) {
	var gotPath, gotEnd string

	client := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotEnd = r.URL.Query().Get("endDateTime")
		writeJSON(t, w, map[string]any{"value": []any{}})
	})

	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	if _, err := client.ListEvents(ListEventsOptions{CalendarID: "cal-1", Start: start}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotPath != "/me/calendars/cal-1/calendarView" {
		t.Errorf("expected path /me/calendars/cal-1/calendarView, got %q", gotPath)
	}
	if gotEnd != "2027-12-01T00:00:00Z" {
		t.Errorf("expected an open end a year on, got %q", gotEnd)
	}
}
