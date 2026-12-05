// Package schedule parses rule schedules from config.yaml and answers whether
// a particular minute matches them.
//
// Two notations are supported:
//
//   - cron: a classic five-field expression, evaluated by robfig/cron;
//   - time: an ESPHome-like set of windows (hours, minutes, days_of_week,
//     days_of_month, months) combined with AND.
//
// Callers are responsible for converting a moment to the rule's time zone
// before calling Match.
package schedule

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

// Matcher reports whether minute falls into a schedule window.
type Matcher interface {
	Match(minute time.Time) bool
}

// Field is a parsed cron-like value list such as "1-3,6-9" or "*".
type Field struct {
	all    bool
	values map[int]bool
}

// Match reports whether v belongs to the value list.
func (f Field) Match(v int) bool {
	if f.all {
		return true
	}
	return f.values[v]
}

var weekdayNames = map[string]int{
	"SUN": 0,
	"MON": 1,
	"TUE": 2,
	"WED": 3,
	"THU": 4,
	"FRI": 5,
	"SAT": 6,
}

// ParseMinutes parses the minutes field (0-59).
func ParseMinutes(spec string) (Field, error) {
	return parseField(spec, 0, 59, nil, nil)
}

// ParseHours parses the hours field (0-23).
func ParseHours(spec string) (Field, error) {
	return parseField(spec, 0, 23, nil, nil)
}

// ParseDaysOfMonth parses the days_of_month field (1-31).
func ParseDaysOfMonth(spec string) (Field, error) {
	return parseField(spec, 1, 31, nil, nil)
}

// ParseMonths parses the months field (1-12).
func ParseMonths(spec string) (Field, error) {
	return parseField(spec, 1, 12, nil, nil)
}

// ParseDaysOfWeek parses the days_of_week field (0-7 where 0 and 7 mean
// Sunday, or SUN..SAT).
func ParseDaysOfWeek(spec string) (Field, error) {
	return parseField(spec, 0, 7, weekdayNames, normalizeWeekday)
}

func normalizeWeekday(v int) int {
	if v == 7 {
		return 0
	}
	return v
}

func parseField(spec string, min, max int, names map[string]int, norm func(int) int) (Field, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" || spec == "*" {
		return Field{all: true}, nil
	}

	field := Field{values: make(map[int]bool)}
	for _, raw := range strings.Split(spec, ",") {
		part := strings.TrimSpace(raw)
		if part == "" {
			return Field{}, fmt.Errorf("empty list item in %q", spec)
		}

		base, stepSpec, hasStep := strings.Cut(part, "/")
		step := 1
		if hasStep {
			n, err := strconv.Atoi(strings.TrimSpace(stepSpec))
			if err != nil || n <= 0 {
				return Field{}, fmt.Errorf("invalid step %q in %q", stepSpec, part)
			}
			step = n
		}

		lo, hi, err := parseRange(base, min, max, names)
		if err != nil {
			return Field{}, err
		}
		for v := lo; v <= hi; v += step {
			key := v
			if norm != nil {
				key = norm(v)
			}
			field.values[key] = true
		}
	}
	return field, nil
}

func parseRange(base string, min, max int, names map[string]int) (int, int, error) {
	base = strings.TrimSpace(base)
	if base == "*" {
		return min, max, nil
	}

	if loSpec, hiSpec, ok := strings.Cut(base, "-"); ok {
		lo, err := parseValue(loSpec, names)
		if err != nil {
			return 0, 0, err
		}
		hi, err := parseValue(hiSpec, names)
		if err != nil {
			return 0, 0, err
		}
		if lo < min || hi > max || lo > hi {
			return 0, 0, fmt.Errorf("range %q is outside %d..%d or reversed", base, min, max)
		}
		return lo, hi, nil
	}

	v, err := parseValue(base, names)
	if err != nil {
		return 0, 0, err
	}
	if v < min || v > max {
		return 0, 0, fmt.Errorf("value %q is outside %d..%d", base, min, max)
	}
	return v, v, nil
}

func parseValue(tok string, names map[string]int) (int, error) {
	tok = strings.TrimSpace(tok)
	if tok == "" {
		return 0, fmt.Errorf("empty value")
	}
	if names != nil {
		if v, ok := names[strings.ToUpper(tok)]; ok {
			return v, nil
		}
	}
	v, err := strconv.Atoi(tok)
	if err != nil {
		return 0, fmt.Errorf("invalid value %q", tok)
	}
	return v, nil
}

// WindowSpec is the raw YAML form of a time window. Empty fields mean "*".
type WindowSpec struct {
	Hours       string
	Minutes     string
	DaysOfWeek  string
	DaysOfMonth string
	Months      string
}

// Window is a compiled time window: every field is ANDed.
type Window struct {
	Hours       Field
	Minutes     Field
	DaysOfWeek  Field
	DaysOfMonth Field
	Months      Field
}

// ParseWindow compiles a WindowSpec.
func ParseWindow(spec WindowSpec) (Window, error) {
	var (
		w   Window
		err error
	)
	if w.Hours, err = ParseHours(spec.Hours); err != nil {
		return Window{}, fmt.Errorf("hours: %w", err)
	}
	if w.Minutes, err = ParseMinutes(spec.Minutes); err != nil {
		return Window{}, fmt.Errorf("minutes: %w", err)
	}
	if w.DaysOfWeek, err = ParseDaysOfWeek(spec.DaysOfWeek); err != nil {
		return Window{}, fmt.Errorf("days_of_week: %w", err)
	}
	if w.DaysOfMonth, err = ParseDaysOfMonth(spec.DaysOfMonth); err != nil {
		return Window{}, fmt.Errorf("days_of_month: %w", err)
	}
	if w.Months, err = ParseMonths(spec.Months); err != nil {
		return Window{}, fmt.Errorf("months: %w", err)
	}
	return w, nil
}

// Match reports whether t falls into the window. Bounds are inclusive by unit:
// hours "1-3" matches 01:00:00 through 03:59:59.999.
func (w Window) Match(t time.Time) bool {
	return w.Minutes.Match(t.Minute()) &&
		w.Hours.Match(t.Hour()) &&
		w.DaysOfMonth.Match(t.Day()) &&
		w.Months.Match(int(t.Month())) &&
		w.DaysOfWeek.Match(int(t.Weekday()))
}

// Cron is a compiled cron expression.
type Cron struct {
	schedule cron.Schedule
}

// ParseCron compiles a five-field cron expression. When tz is not empty, the
// expression is prefixed with CRON_TZ so it is evaluated in that zone.
func ParseCron(expr, tz string) (Cron, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return Cron{}, fmt.Errorf("cron expression is empty")
	}
	if tz != "" {
		expr = "CRON_TZ=" + tz + " " + expr
	}
	sched, err := cron.ParseStandard(expr)
	if err != nil {
		return Cron{}, err
	}
	return Cron{schedule: sched}, nil
}

// Match reports whether minute starts a cron activation.
func (c Cron) Match(minute time.Time) bool {
	return c.schedule.Next(minute.Add(-time.Nanosecond)).Equal(minute)
}
