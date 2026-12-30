package datetime

import (
	"testing"
	"time"
	_ "time/tzdata"
)

func TestWeekBoundariesSkippedMidnight(t *testing.T) {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}

	// On November 4 the clocks jumped from 23:59:59 to 01:00.
	start := time.Date(2018, time.November, 4, 1, 0, 0, 0, loc)
	end := time.Date(2018, time.November, 11, 23, 59, 59, 999999999, loc)
	for _, hour := range []int{0, 12} {
		monday := time.Date(2018, time.November, 5, hour, 30, 0, 0, loc)
		if got := BeginOfWeek(monday, time.Sunday); got != start {
			t.Errorf("BeginOfWeek(%v, Sunday) = %v, want %v", monday, got, start)
		}
		if got := EndOfWeek(monday, time.Sunday); got != end {
			t.Errorf("EndOfWeek(%v, Sunday) = %v, want %v", monday, got, end)
		}
	}
}

func TestWeekBoundariesRepeatedMidnight(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Amman")
	if err != nil {
		t.Fatal(err)
	}

	// Friday started at 21:00 UTC on Thursday and midnight repeated an hour later.
	first := time.Date(2020, time.October, 29, 21, 0, 0, 0, time.UTC).In(loc)
	if got := BeginOfWeek(first.Add(30*time.Minute), time.Friday); got != first {
		t.Errorf("BeginOfWeek = %v, want %v", got, first)
	}
	if got, want := EndOfWeek(first.Add(-time.Hour), time.Thursday), first.Add(-time.Nanosecond); got != want {
		t.Errorf("EndOfWeek = %v, want %v", got, want)
	}
}

func TestEndOfWeekRepeatedEvening(t *testing.T) {
	loc, err := time.LoadLocation("America/Goose_Bay")
	if err != nil {
		t.Fatal(err)
	}

	// At 00:01 on Sunday, the clock went back to 23:01 on Saturday.
	sunday := time.Date(2009, time.November, 1, 4, 0, 0, 0, time.UTC).In(loc)
	saturday := sunday.Add(-30 * time.Minute)
	if got, want := EndOfWeek(saturday, time.Saturday), sunday.Add(-time.Nanosecond); got != want {
		t.Errorf("EndOfWeek(%v, Saturday) = %v, want %v", saturday, got, want)
	}
}

func TestWeekBoundariesSkippedDate(t *testing.T) {
	loc, err := time.LoadLocation("Pacific/Guam")
	if err != nil {
		t.Fatal(err)
	}

	// Guam went directly from Monday, December 30 to Wednesday, January 1.
	wednesday := time.Date(1845, time.January, 1, 0, 0, 0, 0, loc)
	monday := wednesday.Add(-time.Hour)
	if got, want := EndOfWeek(monday, time.Monday), wednesday.Add(-time.Nanosecond); got != want {
		t.Errorf("EndOfWeek(%v, Monday) = %v, want %v", monday, got, want)
	}
}
