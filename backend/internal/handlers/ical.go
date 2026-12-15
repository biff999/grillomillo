package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/biff999/grillomillo/backend/internal/db"
)

func (h *Handler) ExportIcal(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	var id int
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	event, err := db.GetEvent(h.db, id)
	if err != nil {
		http.Error(w, "event not found", http.StatusNotFound)
		return
	}

	ics := buildICS(event.Title, event.Date, event.Description, event.Location, event.ID)

	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="event-%d.ics"`, event.ID))
	w.Write([]byte(ics))
}

func buildICS(title string, date time.Time, description, location *string, id int) string {
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\n")
	b.WriteString("VERSION:2.0\r\n")
	b.WriteString("PRODID:-//Grillomillo//Event//DE\r\n")
	b.WriteString("CALSCALE:GREGORIAN\r\n")
	b.WriteString("METHOD:PUBLISH\r\n")
	b.WriteString("BEGIN:VEVENT\r\n")
	b.WriteString(fmt.Sprintf("UID:event-%d@grillomillo.de\r\n", id))
	b.WriteString(fmt.Sprintf("DTSTAMP:%s\r\n", time.Now().UTC().Format("20060102T150405Z")))

	if date.Hour() == 0 && date.Minute() == 0 {
		// All-day event
		b.WriteString(fmt.Sprintf("DTSTART;VALUE=DATE:%s\r\n", date.Format("20060102")))
		b.WriteString(fmt.Sprintf("DTEND;VALUE=DATE:%s\r\n", date.Add(24*time.Hour).Format("20060102")))
	} else {
		b.WriteString(fmt.Sprintf("DTSTART:%s\r\n", date.UTC().Format("20060102T150405Z")))
		b.WriteString(fmt.Sprintf("DTEND:%s\r\n", date.Add(2*time.Hour).UTC().Format("20060102T150405Z")))
	}

	b.WriteString(fmt.Sprintf("SUMMARY:%s\r\n", escapeICS(title)))
	if description != nil && *description != "" {
		b.WriteString(fmt.Sprintf("DESCRIPTION:%s\r\n", escapeICS(*description)))
	}
	if location != nil && *location != "" {
		b.WriteString(fmt.Sprintf("LOCATION:%s\r\n", escapeICS(*location)))
	}
	b.WriteString("END:VEVENT\r\n")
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
