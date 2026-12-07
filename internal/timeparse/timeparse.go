package timeparse

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var digitsOnly = regexp.MustCompile(`^\d{1,4}$`)

// ParseWorkDuration parses convenient work-duration forms.
// Bare numbers such as "5" are interpreted as hours.
func ParseWorkDuration(input string) (time.Duration, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return 0, fmt.Errorf("duration is required")
	}

	if duration, err := time.ParseDuration(input); err == nil {
		if duration <= 0 {
			return 0, fmt.Errorf("duration must be positive")
		}
		return duration, nil
	}

	if strings.Contains(input, ":") {
		parts := strings.Split(input, ":")
		if len(parts) != 2 {
			return 0, fmt.Errorf("invalid duration %q", input)
		}
		hours, err := strconv.Atoi(parts[0])
		if err != nil {
			return 0, fmt.Errorf("invalid hours in %q", input)
		}
		minutes, err := strconv.Atoi(parts[1])
		if err != nil {
			return 0, fmt.Errorf("invalid minutes in %q", input)
		}
		if hours < 0 || minutes < 0 || minutes > 59 || hours == 0 && minutes == 0 {
			return 0, fmt.Errorf("invalid duration %q", input)
		}
		return time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute, nil
	}

	hours, err := strconv.ParseFloat(input, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid duration %q", input)
	}
	if hours <= 0 {
		return 0, fmt.Errorf("duration must be positive")
	}
	return time.Duration(hours * float64(time.Hour)), nil
}

// ParseStartTime parses convenient CLI time forms into a concrete timestamp.
// Bare times such as "800", "8", or "08:30" are interpreted for base's date.
func ParseStartTime(input string, base time.Time) (time.Time, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return base, nil
	}
	if parsed, ok := parseDateTime(input, base.Location()); ok {
		return parsed, nil
	}
	hour, minute, err := parseClock(input)
	if err != nil {
		return time.Time{}, err
	}
	return atClock(base, hour, minute), nil
}

// ParseEndTime parses an end time for a session that started at start.
// Bare times resolve to their first occurrence at or after start, so a
// forgotten session ends on its own day and a night shift on the next one.
func ParseEndTime(input string, start time.Time) (time.Time, error) {
	input = strings.TrimSpace(input)
	if parsed, ok := parseDateTime(input, start.Location()); ok {
		return parsed, nil
	}
	hour, minute, err := parseClock(input)
	if err != nil {
		return time.Time{}, err
	}
	end := atClock(start, hour, minute)
	if end.Before(start) {
		end = atClock(start.AddDate(0, 0, 1), hour, minute)
	}
	return end, nil
}

func parseDateTime(input string, location *time.Location) (time.Time, bool) {
	for _, layout := range []string{
		"2006-01-02 15:04",
		"2006-01-02 1504",
		"2006-01-02 15",
		time.RFC3339,
	} {
		if parsed, err := time.ParseInLocation(layout, input, location); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

func parseClock(input string) (int, int, error) {
	var hour, minute int
	switch {
	case strings.Contains(input, ":"):
		parts := strings.Split(input, ":")
		if len(parts) != 2 {
			return 0, 0, fmt.Errorf("invalid time %q", input)
		}
		var err error
		if hour, err = strconv.Atoi(parts[0]); err != nil {
			return 0, 0, fmt.Errorf("invalid hour in %q", input)
		}
		if minute, err = strconv.Atoi(parts[1]); err != nil {
			return 0, 0, fmt.Errorf("invalid minute in %q", input)
		}
	case digitsOnly.MatchString(input):
		n, err := strconv.Atoi(input)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid time %q", input)
		}
		if len(input) <= 2 {
			hour = n
		} else {
			hour, minute = n/100, n%100
		}
	default:
		return 0, 0, fmt.Errorf("invalid time %q", input)
	}
	if hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return 0, 0, fmt.Errorf("invalid time %q", input)
	}
	return hour, minute, nil
}

func atClock(day time.Time, hour, minute int) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), hour, minute, 0, 0, day.Location())
}
