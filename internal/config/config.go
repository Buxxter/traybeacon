// Package config loads and validates config.yaml.
//
// The file is a mapping of tracker ids to trackers, similar to the `services`
// section of docker-compose. The id is the stable identity of the tray icon;
// the human-readable `name` can be changed without losing the icon position.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	"github.com/buxxter/traybeacon/internal/schedule"
)

const (
	maxFileSize = 1 << 20 // 1 MiB
	maxIDLen    = 64
	maxNameLen  = 120
	maxIconLen  = 64
	maxLabelLen = 120
)

var (
	iconNameRE = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	hexColorRE = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	idRE       = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
)

// namedColors maps the accepted color names to #RRGGBB values.
var namedColors = map[string]string{
	"black":  "#000000",
	"white":  "#ffffff",
	"red":    "#ff0000",
	"green":  "#008000",
	"blue":   "#0000ff",
	"yellow": "#ffff00",
	"orange": "#ffa500",
	"purple": "#800080",
	"gray":   "#808080",
	"teal":   "#008080",
	"pink":   "#ffc0cb",
	"brown":  "#a52a2a",
}

// Scalar accepts both strings and numbers in YAML, so that "hours: 5" and
// `hours: "5"` are equivalent.
type Scalar string

// UnmarshalYAML implements yaml.Unmarshaler.
func (s *Scalar) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.ScalarNode {
		return fmt.Errorf("expected a scalar, got %s", node.Tag)
	}
	*s = Scalar(node.Value)
	return nil
}

// State is the visual state of one tray icon.
type State struct {
	Icon    string
	Color   string
	Label   string
	TZ      string
	Visible bool
}

// TimeSpec is the ESPHome-like time window form.
type TimeSpec struct {
	Hours       Scalar `yaml:"hours"`
	Minutes     Scalar `yaml:"minutes"`
	DaysOfWeek  Scalar `yaml:"days_of_week"`
	DaysOfMonth Scalar `yaml:"days_of_month"`
	Months      Scalar `yaml:"months"`
}

// Rule is a single schedule rule. Exactly one of Cron and Time must be set.
type Rule struct {
	Cron    string    `yaml:"cron"`
	Time    *TimeSpec `yaml:"time"`
	Icon    *string   `yaml:"icon"`
	Color   *string   `yaml:"color"`
	Label   *string   `yaml:"label"`
	TZ      *string   `yaml:"tz"`
	Visible *bool     `yaml:"visible"`

	// State is the resolved state with values inherited from the tracker.
	State State `yaml:"-"`
	// At matches the rule at a given minute.
	At schedule.Matcher `yaml:"-"`
}

// Tracker is one tray icon with its rules.
type Tracker struct {
	// ID is the key in the config mapping, used as the icon identity.
	ID string `yaml:"-"`

	Name    string `yaml:"name"`
	Icon    string `yaml:"icon"`
	Color   string `yaml:"color"`
	Label   string `yaml:"label"`
	TZ      string `yaml:"tz"`
	Visible *bool  `yaml:"visible"`
	Rules   []Rule `yaml:"rules"`

	// Base is the resolved default state of the tracker.
	Base State `yaml:"-"`
}

// Load reads and validates a config file.
func Load(path string) ([]Tracker, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	return Parse(data)
}

// Parse decodes and validates YAML config data. Trackers keep the order in
// which they appear in the file.
func Parse(data []byte) ([]Tracker, error) {
	if len(data) > maxFileSize {
		return nil, fmt.Errorf("config is larger than %d bytes", maxFileSize)
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	var root yaml.Node
	if err := decoder.Decode(&root); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, nil
		}
		return nil, fmt.Errorf("parse config: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, errors.New("config must contain exactly one YAML document")
		}
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if root.Kind != yaml.DocumentNode || len(root.Content) != 1 {
		return nil, errors.New("config must be a mapping of tracker ids")
	}
	body := root.Content[0]
	if body.Kind != yaml.MappingNode {
		return nil, errors.New("config must be a mapping of tracker ids")
	}

	trackers := make([]Tracker, 0, len(body.Content)/2)
	seen := make(map[string]bool, len(body.Content)/2)
	for i := 0; i+1 < len(body.Content); i += 2 {
		keyNode := body.Content[i]
		if keyNode.Kind != yaml.ScalarNode {
			return nil, fmt.Errorf("tracker id at line %d must be a scalar", keyNode.Line)
		}
		id := strings.TrimSpace(keyNode.Value)
		if seen[id] {
			return nil, fmt.Errorf("duplicate tracker id %q", id)
		}
		seen[id] = true

		var tracker Tracker
		if err := decodeStrict(body.Content[i+1], &tracker); err != nil {
			return nil, fmt.Errorf("tracker %q: %w", id, err)
		}
		tracker.ID = id
		trackers = append(trackers, tracker)
	}

	if err := compile(trackers); err != nil {
		return nil, err
	}
	return trackers, nil
}

func decodeStrict(node *yaml.Node, out any) error {
	data, err := yaml.Marshal(node)
	if err != nil {
		return err
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(out); err != nil {
		return err
	}
	return nil
}

func compile(trackers []Tracker) error {
	var problems []string
	add := func(path, format string, args ...any) {
		problems = append(problems, path+": "+fmt.Sprintf(format, args...))
	}

	for i := range trackers {
		tracker := &trackers[i]
		path := fmt.Sprintf("tracker %q", tracker.ID)

		if err := validateID(tracker.ID); err != nil {
			add(path+".id", "%v", err)
		}

		tracker.Name = strings.TrimSpace(tracker.Name)
		if utf8.RuneCountInString(tracker.Name) > maxNameLen {
			add(path+".name", "name is longer than %d characters", maxNameLen)
		}

		fallbackLabel := tracker.Name
		if fallbackLabel == "" {
			fallbackLabel = tracker.ID
		}

		base := State{
			Icon:    tracker.Icon,
			Color:   tracker.Color,
			Label:   tracker.Label,
			TZ:      tracker.TZ,
			Visible: true,
		}
		if tracker.Visible != nil {
			base.Visible = *tracker.Visible
		}
		if err := normalizeState(&base, fallbackLabel); err != nil {
			add(path, "%v", err)
		}
		tracker.Base = base

		for j := range tracker.Rules {
			rule := &tracker.Rules[j]
			rulePath := fmt.Sprintf("%s.rules[%d]", path, j)

			hasCron := strings.TrimSpace(rule.Cron) != ""
			hasTime := rule.Time != nil
			if hasCron == hasTime {
				add(rulePath, "exactly one of cron or time is required")
				continue
			}

			tz := base.TZ
			if rule.TZ != nil {
				resolved, err := normalizeTZ(*rule.TZ)
				if err != nil {
					add(rulePath+".tz", "%v", err)
				} else {
					tz = resolved
				}
			}

			state := base
			if rule.Icon != nil {
				state.Icon = strings.TrimSpace(*rule.Icon)
				if err := validateIcon(state.Icon); err != nil {
					add(rulePath+".icon", "%v", err)
				}
			}
			if rule.Color != nil {
				color, err := normalizeColor(*rule.Color)
				if err != nil {
					add(rulePath+".color", "%v", err)
				} else {
					state.Color = color
				}
			}
			if rule.Label != nil {
				state.Label = strings.TrimSpace(*rule.Label)
				if utf8.RuneCountInString(state.Label) > maxLabelLen {
					add(rulePath+".label", "label is longer than %d characters", maxLabelLen)
				}
			}
			if rule.Visible != nil {
				state.Visible = *rule.Visible
			}
			state.TZ = tz
			rule.State = state

			if hasTime {
				matcher, err := schedule.ParseWindow(schedule.WindowSpec{
					Hours:       string(rule.Time.Hours),
					Minutes:     string(rule.Time.Minutes),
					DaysOfWeek:  string(rule.Time.DaysOfWeek),
					DaysOfMonth: string(rule.Time.DaysOfMonth),
					Months:      string(rule.Time.Months),
				})
				if err != nil {
					add(rulePath+".time", "%v", err)
				} else {
					rule.At = matcher
				}
				continue
			}

			matcher, err := schedule.ParseCron(rule.Cron, tz)
			if err != nil {
				add(rulePath+".cron", "%v", err)
			} else {
				rule.At = matcher
			}
		}
	}

	if len(problems) > 0 {
		return fmt.Errorf("invalid config:\n  %s", strings.Join(problems, "\n  "))
	}
	return nil
}

// Matches reports whether the rule is active at the given moment.
func (r Rule) Matches(now time.Time) bool {
	if r.At == nil {
		return false
	}
	loc := time.Local
	if r.State.TZ != "" {
		if loaded, err := time.LoadLocation(r.State.TZ); err == nil {
			loc = loaded
		}
	}
	return r.At.Match(now.In(loc))
}

// StateAt returns the tracker state for the given moment: the state of the
// first matching rule, or Base when no rule matches.
func (t Tracker) StateAt(now time.Time) State {
	minute := now.Truncate(time.Minute)
	for _, rule := range t.Rules {
		if rule.Matches(minute) {
			return rule.State
		}
	}
	return t.Base
}

func validateID(id string) error {
	if id == "" {
		return errors.New("tracker id is empty")
	}
	if len(id) > maxIDLen {
		return fmt.Errorf("tracker id is longer than %d characters", maxIDLen)
	}
	if !idRE.MatchString(id) {
		return fmt.Errorf("tracker id %q must contain only letters, digits, '.', '_' and '-'", id)
	}
	return nil
}

func normalizeState(state *State, fallbackLabel string) error {
	state.Icon = strings.TrimSpace(state.Icon)
	if err := validateIcon(state.Icon); err != nil {
		return fmt.Errorf("icon: %w", err)
	}

	color, err := normalizeColor(state.Color)
	if err != nil {
		return fmt.Errorf("color: %w", err)
	}
	if color == "" {
		color = "#ffffff"
	}
	state.Color = color

	state.Label = strings.TrimSpace(state.Label)
	if state.Label == "" {
		state.Label = fallbackLabel
	}
	if utf8.RuneCountInString(state.Label) > maxLabelLen {
		return fmt.Errorf("label is longer than %d characters", maxLabelLen)
	}

	tz, err := normalizeTZ(state.TZ)
	if err != nil {
		return fmt.Errorf("tz: %w", err)
	}
	state.TZ = tz
	return nil
}

func validateIcon(icon string) error {
	if icon == "" {
		return errors.New("icon is required")
	}
	name, ok := strings.CutPrefix(icon, "mdi:")
	if !ok {
		return errors.New(`icon must use the "mdi:" prefix`)
	}
	if name == "" {
		return errors.New(`icon name after "mdi:" is empty`)
	}
	if len(name) > maxIconLen {
		return fmt.Errorf("icon name is longer than %d characters", maxIconLen)
	}
	if !iconNameRE.MatchString(name) {
		return fmt.Errorf("icon name %q must contain only lowercase letters, digits and dashes", name)
	}
	return nil
}

func normalizeColor(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	if hexColorRE.MatchString(value) {
		return strings.ToLower(value), nil
	}
	if hex, ok := namedColors[strings.ToLower(value)]; ok {
		return hex, nil
	}
	if hex, ok := parseRGB(value); ok {
		return hex, nil
	}
	return "", fmt.Errorf("color %q must be #RRGGBB, rgb(r,g,b) or a known name", value)
}

// parseRGB accepts "rgb(255,0,0)", "(255,0,0)" and "255,0,0".
func parseRGB(value string) (string, bool) {
	rest := value
	lower := strings.ToLower(rest)
	if strings.HasPrefix(lower, "rgb") {
		rest = strings.TrimSpace(rest[len("rgb"):])
		if !strings.HasPrefix(rest, "(") || !strings.HasSuffix(rest, ")") {
			return "", false
		}
		rest = rest[1 : len(rest)-1]
	} else if strings.HasPrefix(rest, "(") {
		if !strings.HasSuffix(rest, ")") {
			return "", false
		}
		rest = rest[1 : len(rest)-1]
	}

	parts := strings.Split(rest, ",")
	if len(parts) != 3 {
		return "", false
	}
	var rgb [3]int
	for i, part := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || n < 0 || n > 255 {
			return "", false
		}
		rgb[i] = n
	}
	return fmt.Sprintf("#%02x%02x%02x", rgb[0], rgb[1], rgb[2]), true
}

func normalizeTZ(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || strings.EqualFold(value, "system") {
		return "", nil
	}
	if _, err := time.LoadLocation(value); err != nil {
		return "", fmt.Errorf("unknown time zone %q", value)
	}
	return value, nil
}
