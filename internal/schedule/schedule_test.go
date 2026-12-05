package schedule

import (
	"testing"
	"time"

	_ "time/tzdata"
)

func TestParseField(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		spec    string
		min     int
		max     int
		parse   func(string) (Field, error)
		match   []int
		nomatch []int
		wantErr bool
	}{
		{
			name: "wildcard", spec: "*", parse: ParseHours,
			match: []int{0, 12, 23},
		},
		{
			name: "single", spec: "5", parse: ParseHours,
			match: []int{5}, nomatch: []int{4, 6},
		},
		{
			name: "range", spec: "1-3", parse: ParseHours,
			match: []int{1, 2, 3}, nomatch: []int{0, 4},
		},
		{
			name: "list and range", spec: "1,5,9-11", parse: ParseHours,
			match: []int{1, 5, 9, 10, 11}, nomatch: []int{2, 8, 12},
		},
		{
			name: "step", spec: "0-30/15", parse: ParseMinutes,
			match: []int{0, 15, 30}, nomatch: []int{1, 14, 31},
		},
		{
			name: "step from wildcard", spec: "*/20", parse: ParseMinutes,
			match: []int{0, 20, 40}, nomatch: []int{10, 59},
		},
		{
			name: "weekday names", spec: "MON-FRI", parse: ParseDaysOfWeek,
			match: []int{1, 2, 3, 4, 5}, nomatch: []int{0, 6},
		},
		{
			name: "weekday seven is sunday", spec: "7", parse: ParseDaysOfWeek,
			match: []int{0}, nomatch: []int{1, 6},
		},
		{
			name: "weekday range with seven", spec: "5-7", parse: ParseDaysOfWeek,
			match: []int{5, 6, 0}, nomatch: []int{1, 2},
		},
		{name: "hour out of range", spec: "25", parse: ParseHours, wantErr: true},
		{name: "reversed range", spec: "SAT-MON", parse: ParseDaysOfWeek, wantErr: true},
		{name: "zero step", spec: "*/0", parse: ParseHours, wantErr: true},
		{name: "bad value", spec: "abc", parse: ParseHours, wantErr: true},
		{name: "empty item", spec: "1,,2", parse: ParseHours, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			field, err := tc.parse(tc.spec)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ParseField(%q) = nil error, want error", tc.spec)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseField(%q): %v", tc.spec, err)
			}
			for _, v := range tc.match {
				if !field.Match(v) {
					t.Errorf("%q does not match %d", tc.spec, v)
				}
			}
			for _, v := range tc.nomatch {
				if field.Match(v) {
					t.Errorf("%q unexpectedly matches %d", tc.spec, v)
				}
			}
		})
	}
}

// monday is 2026-12-07 00:00 UTC; 2026-12-05 is Saturday.
var (
	monday  = time.Date(2026, time.December, 7, 0, 0, 0, 0, time.UTC)
	saturday = time.Date(2026, time.December, 5, 0, 0, 0, 0, time.UTC)
)

func TestWindowMatch(t *testing.T) {
	t.Parallel()

	window, err := ParseWindow(WindowSpec{
		Hours:      "1-3,6-9",
		DaysOfWeek: "MON-FRI",
	})
	if err != nil {
		t.Fatalf("ParseWindow: %v", err)
	}

	cases := []struct {
		name string
		at   time.Time
		want bool
	}{
		{"start of window", monday.Add(1 * time.Hour), true},
		{"inside window", monday.Add(2*time.Hour + 30*time.Minute), true},
		{"last second of window", monday.Add(3*time.Hour + 59*time.Minute + 59*time.Second + 999*time.Millisecond), true},
		{"exclusive end", monday.Add(4 * time.Hour), false},
		{"gap between windows", monday.Add(5 * time.Hour), false},
		{"second window", monday.Add(6 * time.Hour), true},
		{"after windows", monday.Add(10 * time.Hour), false},
		{"weekend", saturday.Add(2 * time.Hour), false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := window.Match(tc.at); got != tc.want {
				t.Errorf("Match(%s) = %v, want %v", tc.at.Format(time.RFC3339), got, tc.want)
			}
		})
	}
}

func TestWindowDefaults(t *testing.T) {
	t.Parallel()

	window, err := ParseWindow(WindowSpec{})
	if err != nil {
		t.Fatalf("ParseWindow: %v", err)
	}
	if !window.Match(monday.Add(13*time.Hour + 37*time.Minute)) {
		t.Error("empty spec should match every minute")
	}
}

func TestWindowErrors(t *testing.T) {
	t.Parallel()

	if _, err := ParseWindow(WindowSpec{Hours: "25"}); err == nil {
		t.Error("hours 25 should be rejected")
	}
	if _, err := ParseWindow(WindowSpec{DaysOfWeek: "SAT-MON"}); err == nil {
		t.Error("week-wrapping range should be rejected")
	}
}

func TestCronMatch(t *testing.T) {
	t.Parallel()

	sched, err := ParseCron("0 2 * * *", "")
	if err != nil {
		t.Fatalf("ParseCron: %v", err)
	}

	at := time.Date(2026, time.December, 7, 2, 0, 0, 0, time.Local)
	if !sched.Match(at) {
		t.Error("02:00 should match")
	}
	if sched.Match(at.Add(time.Minute)) {
		t.Error("02:01 should not match")
	}
	if sched.Match(at.Add(-time.Minute)) {
		t.Error("01:59 should not match")
	}
}

func TestCronWithTimezone(t *testing.T) {
	t.Parallel()

	loc, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Fatalf("LoadLocation: %v", err)
	}

	sched, err := ParseCron("0 2 * * *", "Asia/Tokyo")
	if err != nil {
		t.Fatalf("ParseCron: %v", err)
	}

	at := time.Date(2026, time.December, 7, 2, 0, 0, 0, loc)
	if !sched.Match(at) {
		t.Errorf("02:00 Tokyo should match, got no")
	}
	if sched.Match(at.Add(time.Hour)) {
		t.Error("03:00 Tokyo should not match")
	}
}
