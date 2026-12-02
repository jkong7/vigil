package claude

import (
	"testing"
	"time"
)

func TestActivityUsesLocalCalendarDays(t *testing.T) {
	loc, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	mar := func(day int) time.Time {
		return time.Date(2026, time.March, day, 12, 0, 0, 0, loc)
	}
	sessions := []Session{{Project: "/dev/app", PromptTimes: []time.Time{mar(8).UTC(), mar(9).UTC()}}}

	days := Activity(sessions, 2, mar(9))
	if got := days[1]; got.Date != "2026-03-09" || got.Prompts != 1 ||
		got.Sessions != 1 || got.Projects["app"] != 1 {
		t.Errorf("March 9 bucket = %+v, want one prompt and one session", got)
	}
	days = Activity(sessions, 1, mar(9))
	if got := days[0].Prompts; got != 1 {
		t.Errorf("one-day window counted %d prompts, want 1", got)
	}
}
