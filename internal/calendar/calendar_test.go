package calendar

import (
	"strings"
	"testing"
	"time"
)

func TestMonthCalendarAndICS(t *testing.T) {
	birth := time.Date(1992, 7, 14, 9, 30, 0, 0, time.UTC)
	cal := BuildMonthCalendar(2026, 12, &birth, "business")
	if len(cal.Days) != 31 {
		t.Fatalf("expected 31 days in Dec 2026, got %d", len(cal.Days))
	}
	if len(cal.TopDates) != 5 {
		t.Fatalf("expected 5 TopDates, got %d", len(cal.TopDates))
	}
	if !cal.HasBirth {
		t.Fatal("expected HasBirth=true")
	}

	ics := RenderICS(cal, "Виталий")
	if !strings.HasPrefix(ics, "BEGIN:VCALENDAR") || !strings.Contains(ics, "BEGIN:VEVENT") || !strings.Contains(ics, "END:VCALENDAR") {
		t.Fatalf("invalid ICS output: %s", ics)
	}
}
