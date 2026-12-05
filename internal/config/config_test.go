package config

import (
	"strings"
	"testing"
	"time"
)

const validConfig = `
electricity:
  name: Electricity
  icon: mdi:flash
  color: "#e74c3c"
  label: Day tariff
  rules:
    - time:
        hours: 23,0-6
      icon: mdi:weather-night
      color: "#2ecc71"

deepseek-api:
  name: DeepSeek API
  icon: mdi:robot
  tz: UTC
  rules:
    - time:
        hours: 1-3,6-9
        days_of_week: MON-FRI
      label: Peak hours (weekdays, UTC)
    - cron: "0 2 * * *"
      icon: mdi:cloud-upload
`

func TestParseValid(t *testing.T) {
	t.Parallel()

	trackers, err := Parse([]byte(validConfig))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(trackers) != 2 {
		t.Fatalf("got %d trackers, want 2", len(trackers))
	}
	if trackers[0].ID != "electricity" || trackers[1].ID != "deepseek-api" {
		t.Fatalf("order lost: %q, %q", trackers[0].ID, trackers[1].ID)
	}

	electricity := trackers[0]
	if electricity.Base.Color != "#e74c3c" {
		t.Errorf("base color = %q", electricity.Base.Color)
	}
	if electricity.Base.Label != "Day tariff" {
		t.Errorf("base label = %q", electricity.Base.Label)
	}
	if electricity.Rules[0].State.Icon != "mdi:weather-night" {
		t.Errorf("rule icon = %q", electricity.Rules[0].State.Icon)
	}
	if electricity.Rules[0].State.Color != "#2ecc71" {
		t.Errorf("rule color = %q", electricity.Rules[0].State.Color)
	}

	deepseek := trackers[1]
	if deepseek.Base.Color != "#ffffff" {
		t.Errorf("base color = %q, want #ffffff", deepseek.Base.Color)
	}
	if deepseek.Base.Label != "DeepSeek API" {
		t.Errorf("base label = %q, want name", deepseek.Base.Label)
	}
	if deepseek.Base.TZ != "UTC" {
		t.Errorf("base tz = %q", deepseek.Base.TZ)
	}
	if deepseek.Rules[0].State.Color != "#ffffff" {
		t.Errorf("rule should inherit color, got %q", deepseek.Rules[0].State.Color)
	}
	for i, rule := range deepseek.Rules {
		if rule.At == nil {
			t.Errorf("rule %d has no matcher", i)
		}
	}
}

func TestParseEmpty(t *testing.T) {
	t.Parallel()

	for _, src := range []string{"", "{}", "# only a comment\n"} {
		trackers, err := Parse([]byte(src))
		if err != nil {
			t.Fatalf("Parse(%q): %v", src, err)
		}
		if len(trackers) != 0 {
			t.Fatalf("Parse(%q) returned %d trackers", src, len(trackers))
		}
	}
}

func TestParseBOM(t *testing.T) {
	t.Parallel()

	if _, err := Parse([]byte("\xef\xbb\xbf" + validConfig)); err != nil {
		t.Fatalf("Parse with BOM: %v", err)
	}
}

func TestParseUnknownField(t *testing.T) {
	t.Parallel()

	_, err := Parse([]byte(`
a:
  icon: mdi:flash
  lable: typo
`))
	if err == nil || !strings.Contains(err.Error(), "lable") {
		t.Fatalf("expected unknown field error, got %v", err)
	}
}

func TestParseSecondDocument(t *testing.T) {
	t.Parallel()

	_, err := Parse([]byte(`
a:
  icon: mdi:flash
---
b:
  icon: mdi:flash
`))
	if err == nil || !strings.Contains(err.Error(), "one YAML document") {
		t.Fatalf("expected single-document error, got %v", err)
	}
}

func TestParseErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "top level list",
			src:  "- name: A\n",
			want: "mapping of tracker ids",
		},
		{
			name: "missing icon",
			src:  "a:\n  name: A\n",
			want: "icon",
		},
		{
			name: "duplicate id",
			src:  "a:\n  icon: mdi:flash\na:\n  icon: mdi:flash\n",
			want: "duplicate tracker id",
		},
		{
			name: "invalid id",
			src:  "\"bad id\":\n  icon: mdi:flash\n",
			want: "tracker id",
		},
		{
			name: "icon without prefix",
			src:  "a:\n  icon: flash\n",
			want: "mdi:",
		},
		{
			name: "icon name with uppercase",
			src:  "a:\n  icon: \"mdi:Flash\"\n",
			want: "lowercase",
		},
		{
			name: "bad color",
			src:  "a:\n  icon: \"mdi:flash\"\n  color: \"#12345\"\n",
			want: "color",
		},
		{
			name: "rgb out of range",
			src:  "a:\n  icon: \"mdi:flash\"\n  color: \"rgb(300,0,0)\"\n",
			want: "color",
		},
		{
			name: "cron and time together",
			src: `
a:
  icon: "mdi:flash"
  rules:
    - cron: "0 2 * * *"
      time: {hours: "1"}
`,
			want: "exactly one of cron or time",
		},
		{
			name: "no cron and no time",
			src: `
a:
  icon: "mdi:flash"
  rules:
    - label: nothing
`,
			want: "exactly one of cron or time",
		},
		{
			name: "bad cron",
			src: `
a:
  icon: "mdi:flash"
  rules:
    - cron: "not a cron"
`,
			want: "rules[0].cron",
		},
		{
			name: "bad hours",
			src: `
a:
  icon: "mdi:flash"
  rules:
    - time: {hours: "25"}
`,
			want: "rules[0].time",
		},
		{
			name: "bad timezone",
			src:  "a:\n  icon: \"mdi:flash\"\n  tz: \"Mars/Olympus\"\n",
			want: "time zone",
		},
		{
			name: "label too long",
			src:  "a:\n  icon: \"mdi:flash\"\n  label: \"" + strings.Repeat("x", 121) + "\"\n",
			want: "label",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := Parse([]byte(tc.src))
			if err == nil {
				t.Fatalf("Parse() = nil error, want error containing %q", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Parse() error = %q, want substring %q", err, tc.want)
			}
		})
	}
}

func TestColorNormalization(t *testing.T) {
	t.Parallel()

	tests := []struct {
		src  string
		want string
	}{
		{`"#ABCDEF"`, "#abcdef"},
		{`blue`, "#0000ff"},
		{`BLUE`, "#0000ff"},
		{`red`, "#ff0000"},
		{`"rgb(255,0,0)"`, "#ff0000"},
		{`"rgb(0, 128, 255)"`, "#0080ff"},
		{`"(255,255,255)"`, "#ffffff"},
		{`"(1,2,3)"`, "#010203"},
		{`"255,0,0"`, "#ff0000"},
	}

	for _, tc := range tests {
		src := "a:\n  icon: \"mdi:flash\"\n  color: " + tc.src + "\n"
		trackers, err := Parse([]byte(src))
		if err != nil {
			t.Fatalf("Parse(%q): %v", tc.src, err)
		}
		if got := trackers[0].Base.Color; got != tc.want {
			t.Errorf("color %s = %q, want %q", tc.src, got, tc.want)
		}
	}
}

func TestRuleTimezoneOverride(t *testing.T) {
	t.Parallel()

	src := `
t:
  icon: mdi:robot
  tz: Asia/Tokyo
  rules:
    - cron: "0 2 * * *"
      tz: UTC
    - cron: "0 3 * * *"
`
	trackers, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if trackers[0].Base.TZ != "Asia/Tokyo" {
		t.Errorf("base tz = %q", trackers[0].Base.TZ)
	}
	if trackers[0].Rules[0].State.TZ != "UTC" {
		t.Errorf("rule 0 tz = %q, want UTC override", trackers[0].Rules[0].State.TZ)
	}
	if trackers[0].Rules[1].State.TZ != "Asia/Tokyo" {
		t.Errorf("rule 1 tz = %q, want inherited Asia/Tokyo", trackers[0].Rules[1].State.TZ)
	}
}

func TestSystemTimezone(t *testing.T) {
	t.Parallel()

	src := "t:\n  icon: mdi:robot\n  tz: System\n"
	trackers, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if trackers[0].Base.TZ != "" {
		t.Errorf("System should normalize to empty, got %q", trackers[0].Base.TZ)
	}
}

func TestScalarNumbers(t *testing.T) {
	t.Parallel()

	src := `
t:
  icon: "mdi:robot"
  rules:
    - time:
        hours: 5
        minutes: 30
`
	trackers, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if trackers[0].Rules[0].At == nil {
		t.Fatal("rule has no matcher")
	}
}

func TestStateAt(t *testing.T) {
	t.Parallel()

	src := `
power:
  icon: mdi:flash
  color: "#e74c3c"
  label: Day tariff
  rules:
    - time:
        hours: 23,0-6
      icon: mdi:weather-night
      label: Night tariff
`
	trackers, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	tracker := trackers[0]

	night := time.Date(2026, time.December, 4, 23, 30, 0, 0, time.Local)
	if got := tracker.StateAt(night); got.Icon != "mdi:weather-night" || got.Label != "Night tariff" {
		t.Errorf("night state = %+v", got)
	}

	day := time.Date(2026, time.December, 4, 12, 0, 0, 0, time.Local)
	if got := tracker.StateAt(day); got.Icon != "mdi:flash" || got.Label != "Day tariff" {
		t.Errorf("day state = %+v", got)
	}
}

func TestVisibleInheritance(t *testing.T) {
	t.Parallel()

	src := `
work:
  icon: mdi:briefcase
  visible: false
  rules:
    - time:
        hours: 9-18
      visible: true
    - time:
        hours: 19-20
`
	trackers, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if trackers[0].Base.Visible {
		t.Error("base state must be hidden with visible: false")
	}
	if !trackers[0].Rules[0].State.Visible {
		t.Error("rule with visible: true must be visible")
	}
	if trackers[0].Rules[1].State.Visible {
		t.Error("rule without visible must inherit false")
	}
}

func TestVisibleDefault(t *testing.T) {
	t.Parallel()

	trackers, err := Parse([]byte("a:\n  icon: mdi:flash\n"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !trackers[0].Base.Visible {
		t.Error("visible must default to true")
	}
}

func TestStateAtTimezone(t *testing.T) {
	t.Parallel()

	src := `
api:
  icon: mdi:robot
  tz: UTC
  rules:
    - time:
        hours: 1-3
      icon: mdi:fire
`
	trackers, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	utc := time.Date(2026, time.December, 4, 2, 0, 0, 0, time.UTC)
	if got := trackers[0].StateAt(utc); got.Icon != "mdi:fire" {
		t.Errorf("state at 02:00 UTC = %+v", got)
	}
}
