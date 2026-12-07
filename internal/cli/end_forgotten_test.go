package cli

import (
	"strings"
	"testing"
	"time"

	"github.com/Rasalas/work-cli/internal/calendar"
	"github.com/Rasalas/work-cli/internal/db"
)

func forgottenStart() time.Time {
	return calendar.DayStart(time.Now()).AddDate(0, 0, -3).Add(8*time.Hour + 12*time.Minute)
}

func TestEndBareTimeUsesStartDayOfForgottenSession(t *testing.T) {
	useTempWorkDB(t)
	start := forgottenStart()
	runWorkCommand(t, "start", start.Format("2006-01-02 15:04"))

	output := runWorkCommand(t, "end", "1630", "wrapped", "up")

	assertOutputContains(t, output, []string{
		start.Format("2006-01-02") + " 16:30",
		"8h 18m",
	})
}

func TestEndWithoutTimeRejectsForgottenSession(t *testing.T) {
	useTempWorkDB(t)
	start := forgottenStart()
	runWorkCommand(t, "start", start.Format("2006-01-02 15:04"))

	err := runWorkCommandError("end")
	if err == nil || !strings.Contains(err.Error(), "running since "+formatDateTime(start)) {
		t.Fatalf("error = %v, want forgotten session hint", err)
	}
}

func TestEndAtTargetEndsForgottenSessionAtStartDayTarget(t *testing.T) {
	useTempWorkDB(t)
	runWorkCommand(t, "project", "add", "someproject")
	runWorkCommand(t, "project", "set", "someproject", "--weekly", "35h", "--workdays", "mon,tue,wed,thu,fri,sat,sun")
	start := forgottenStart()
	runWorkCommand(t, "start", start.Format("2006-01-02 15:04"))

	output := runWorkCommand(t, "end", "--at-target")

	assertOutputContains(t, output, []string{
		start.Format("2006-01-02") + " 13:12",
		"accounted",
		"5h / 5h",
	})
}

func TestResolveEndTime(t *testing.T) {
	now := time.Date(2026, 12, 7, 9, 0, 0, 0, time.Local)
	session := func(start time.Time) db.Session { return db.Session{StartedAt: start} }
	friday := time.Date(2026, 12, 4, 8, 12, 0, 0, time.Local)
	nightShift := time.Date(2026, 12, 6, 22, 0, 0, 0, time.Local)
	thisMorning := time.Date(2026, 12, 7, 8, 0, 0, 0, time.Local)

	tests := []struct {
		name     string
		input    string
		start    time.Time
		toTarget bool
		want     string
		wantErr  string
	}{
		{name: "bare time on forgotten session", input: "1630", start: friday, want: "2026-12-04 16:30"},
		{name: "explicit date wins", input: "2026-12-05 10:00", start: friday, want: "2026-12-05 10:00"},
		{name: "night shift rolls over", input: "0600", start: nightShift, want: "2026-12-07 06:00"},
		{name: "no time ends now", start: nightShift, want: "2026-12-07 09:00"},
		{name: "no time with target", start: friday, toTarget: true, want: "2026-12-07 09:00"},
		{name: "no time on forgotten session", start: friday, wantErr: "running since 2026-12-04 08:12"},
		{name: "rollover into the future", input: "0700", start: thisMorning, wantErr: "in the future"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolveEndTime(tt.input, session(tt.start), now, tt.toTarget)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveEndTime() error = %v", err)
			}
			if got.Format("2006-01-02 15:04") != tt.want {
				t.Fatalf("resolveEndTime() = %s, want %s", got.Format("2006-01-02 15:04"), tt.want)
			}
		})
	}
}
