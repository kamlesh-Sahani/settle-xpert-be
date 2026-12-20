package controllers

import (
	"testing"
	"time"
)

func TestScheduleDueDate(t *testing.T) {
	start := time.Date(2027, 1, 31, 0, 0, 0, 0, time.UTC)
	for i, want := range []string{"2027-01-31", "2027-02-28", "2027-03-31", "2027-04-30"} {
		if got := scheduleDueDate(start, i).Format("2006-01-02"); got != want {
			t.Fatalf("due date %s, want %s", got, want)
		}
	}
}
