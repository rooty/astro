package calendar

import (
	"fmt"
	"strings"
	"time"
)

// RenderICS exports key lunar phases, eclipses, personal transit peaks, and Top-5 electional dates
// as an RFC 5545 iCalendar (.ics) file.
func RenderICS(cal MonthCalendar, profileName string) string {
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\n")
	b.WriteString("VERSION:2.0\r\n")
	b.WriteString("PRODID:-//Astro Service//Calendar//RU\r\n")
	b.WriteString("CALSCALE:GREGORIAN\r\n")
	b.WriteString("METHOD:PUBLISH\r\n")

	nowStamp := time.Now().UTC().Format("20060102T150405Z")
	topSet := map[string]ElectionalPick{}
	for _, tp := range cal.TopDates {
		topSet[tp.Date] = tp
	}

	writeEvent := func(uid, dateISO, summary, desc string) {
		compact := strings.ReplaceAll(dateISO, "-", "")
		b.WriteString("BEGIN:VEVENT\r\n")
		b.WriteString(fmt.Sprintf("UID:%s@astro-service\r\n", uid))
		b.WriteString(fmt.Sprintf("DTSTAMP:%s\r\n", nowStamp))
		b.WriteString(fmt.Sprintf("DTSTART;VALUE=DATE:%s\r\n", compact))
		b.WriteString(fmt.Sprintf("SUMMARY:%s\r\n", escapeICS(summary)))
		b.WriteString(fmt.Sprintf("DESCRIPTION:%s\r\n", escapeICS(desc)))
		b.WriteString("END:VEVENT\r\n")
	}

	prefix := ""
	if strings.TrimSpace(profileName) != "" {
		prefix = "[" + strings.TrimSpace(profileName) + "] "
	}

	for _, d := range cal.Days {
		if d.MoonPhase == "Новолуние" || d.MoonPhase == "Полнолуние" || d.Eclipse != "" {
			title := prefix + d.MoonPhase + " (" + d.MoonSign + ")"
			if d.Eclipse != "" {
				title = prefix + "⚠️ " + d.Eclipse
			}
			writeEvent("moon-"+d.Date, d.Date, title, fmt.Sprintf("%d-й лунный день, Накшатра: %s", d.LunarDay, d.Nakshatra))
		}
		if tp, ok := topSet[d.Date]; ok {
			writeEvent("elec-"+d.Date, d.Date,
				fmt.Sprintf("%s✨ Благоприятный день (%d/100): %s", prefix, tp.Score, cal.GoalName),
				strings.Join(tp.Reasons, "; "))
		}
		if len(d.TransitPeaks) > 0 {
			writeEvent("tr-"+d.Date, d.Date,
				prefix+"Транзиты: "+strings.Join(d.TransitPeaks, ", "),
				fmt.Sprintf("Луна: %s (%s)", d.MoonSign, d.MoonPhase))
		}
	}

	b.WriteString("END:VCALENDAR\r\n")
	return b.String()
}

func escapeICS(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, ";", "\\;")
	s = strings.ReplaceAll(s, ",", "\\,")
	s = strings.ReplaceAll(s, "\n", "\\n")
	return s
}
