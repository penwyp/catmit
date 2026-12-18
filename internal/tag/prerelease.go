package tagging

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var channelPattern = regexp.MustCompile(`^[A-Za-z][0-9A-Za-z-]*$`)

func ValidateChannel(channel string) error {
	if !channelPattern.MatchString(channel) {
		return fmt.Errorf("invalid prerelease channel %q: use a letter followed by letters, digits or hyphens", channel)
	}
	return nil
}

// The day is part of the counter's scope. Legacy dev.N[.timestamp] and
// other channels use an undated counter. Extra time fields never identify
// a new release with the same counter.
type prereleaseCounter struct {
	channel string
	day     string
	number  string
}

func (v Version) counter() prereleaseCounter {
	parts := strings.Split(v.Prerelease, ".")
	c := prereleaseCounter{channel: parts[0]}
	if len(parts) < 2 {
		return c
	}
	c.number = parts[1]
	if c.channel == "dev" && len(parts) >= 3 && len(parts[1]) == 8 && isNumericIdentifier(parts[2]) {
		if _, err := time.Parse("20060102", parts[1]); err == nil {
			c.day, c.number = parts[1], parts[2]
		}
	}
	return c
}

// ConflictsWith reports whether an existing tag prevents publishing candidate.
func (v Version) ConflictsWith(candidate Version) bool {
	if v.Core().Compare(candidate.Core()) != 0 {
		return false
	}
	if candidate.Prerelease == "" || v.Prerelease == "" {
		return v.Prerelease == ""
	}
	existing, planned := v.counter(), candidate.counter()
	return existing.channel == planned.channel && (existing == planned || v.Compare(candidate) >= 0)
}

// NextPrerelease uses the maximum remote counter in the selected scope.
// A dated dev tag can follow legacy counters, but switching back to dev.N
// would either decrease SemVer precedence or treat a date as a counter.
func NextPrerelease(base Version, channel string, timestamp string, tags []string) (Version, error) {
	if err := ValidateChannel(channel); err != nil {
		return Version{}, err
	}
	var day string
	if channel == "dev" && timestamp != "" {
		day, timestamp, _ = strings.Cut(timestamp, ".")
	}
	var counter uint64
	for _, name := range tags {
		version, err := ParseHistoricalTag(name)
		if err != nil || version.Core().Compare(base.Core()) != 0 {
			continue
		}
		c := version.counter()
		if c.channel != channel || !isNumericIdentifier(c.number) {
			continue
		}
		if c.day != day {
			switch {
			case day == "":
				return Version{}, fmt.Errorf("cannot use --notimestamp after %s on the same core version; omit --notimestamp", name)
			case c.day > day:
				return Version{}, fmt.Errorf("remote tag %s is ahead of %s; check your clock and --timezone", name, day)
			case c.day == "" && (len(c.number) > len(day) || len(c.number) == len(day) && c.number >= day):
				return Version{}, fmt.Errorf("daily dev version for %s cannot advance past legacy counter in %s", day, name)
			}
			continue
		}
		n, err := strconv.ParseUint(c.number, 10, 64)
		if err != nil || n == ^uint64(0) {
			return Version{}, fmt.Errorf("prerelease counter overflow in %q", name)
		}
		if n > counter {
			counter = n
		}
	}
	next := base.Core()
	next.Prerelease = channel
	if day != "" {
		next.Prerelease += "." + day
	}
	next.Prerelease += "." + strconv.FormatUint(counter+1, 10)
	if timestamp != "" {
		next.Prerelease += "." + timestamp
	}
	return next, nil
}

// FormatTimestamp returns the local date, optionally with time and zone.
// Fractional-hour offsets use hyphens, e.g. UTC5-30 or UTC-3-30.
func FormatTimestamp(now time.Time, long bool) string {
	if !long {
		return now.Format("20060102")
	}
	_, offset := now.Zone()
	suffix := "Z"
	if offset != 0 {
		sign := ""
		if offset < 0 {
			sign, offset = "-", -offset
		}
		suffix = fmt.Sprintf("UTC%s%d", sign, offset/3600)
		if offset%3600 != 0 {
			suffix += fmt.Sprintf("-%02d", offset%3600/60)
		}
		if offset%60 != 0 {
			suffix += fmt.Sprintf("-%02d", offset%60)
		}
	}
	return now.Format("20060102.150405") + suffix
}
