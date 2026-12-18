package tagging

import (
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDailyPrereleaseMigrationAndRollover(t *testing.T) {
	base, err := ParseVersion("v1.2.4")
	require.NoError(t, err)
	tags := []string{"1.2.4-dev.2.20261104.0145", "v1.2.4-dev.24.202611051115", "1.2.4-rc.8.202611051115", "v2.0.0-dev.20261106.99", "invalid"}
	for _, tt := range []struct{ channel, timestamp, want string }{
		{"dev", "", "dev.25"},
		{"dev", "20261105", "dev.20261105.1"},
		{"dev", "20261105.153000UTC8", "dev.20261105.2.153000UTC8"},
		{"dev", "20261105", "dev.20261105.3"},
		{"dev", "20261106", "dev.20261106.1"},
		{"rc", "", "rc.9"},
	} {
		next, err := NextPrerelease(base, tt.channel, tt.timestamp, tags)
		require.NoError(t, err)
		require.Equal(t, "v1.2.4-"+tt.want, next.String())
		tags = append(tags, next.String())
	}
	_, err = NextPrerelease(base, "dev", "", tags)
	require.ErrorContains(t, err, "--notimestamp")
	_, err = NextPrerelease(base, "dev", "20261105", tags)
	require.ErrorContains(t, err, "clock")
}

func TestTimestampZones(t *testing.T) {
	instant := time.Date(2026, 11, 5, 7, 30, 0, 0, time.UTC)
	for _, tt := range []struct{ zone, want string }{
		{"Asia/Shanghai", "20261105.153000UTC8"},
		{"UTC", "20261105.073000Z"},
		{"Asia/Tokyo", "20261105.163000UTC9"},
		{"Asia/Kolkata", "20261105.130000UTC5-30"},
		{"Asia/Kathmandu", "20261105.131500UTC5-45"},
		{"America/New_York", "20261105.023000UTC-5"},
		{"America/St_Johns", "20261105.040000UTC-3-30"},
	} {
		t.Run(tt.zone, func(t *testing.T) {
			location, err := time.LoadLocation(tt.zone)
			require.NoError(t, err)
			stamp := FormatTimestamp(instant.In(location), true)
			assert.Equal(t, tt.want, stamp)
			version, err := NextPrerelease(Version{Prefix: "v", Major: 1, Minor: 2, Patch: 3}, "dev", stamp, nil)
			require.NoError(t, err)
			assert.Equal(t, "v1.2.3-dev."+stamp[:8]+".1"+stamp[8:], version.String())
			assert.Empty(t, version.Build)
			assert.Regexp(t, `^[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$`, version.String())
			parsed, err := ParseVersion(version.String())
			require.NoError(t, err)
			assert.Equal(t, version, parsed)
		})
	}
	location, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)
	assert.Equal(t, "20260705.033000UTC-4", FormatTimestamp(time.Date(2026, 7, 5, 7, 30, 0, 0, time.UTC).In(location), true))
}

func TestPrereleaseRejectsInvalidChannelAndOverflow(t *testing.T) {
	for _, channel := range []string{"", "1", "dev.x", "dev+meta", "dev space"} {
		_, err := NextPrerelease(Version{Major: 1}, channel, "", nil)
		require.Error(t, err)
	}
	for _, tag := range []string{"v1.0.0-dev.18446744073709551615", "v1.0.0-dev.18446744073709551616"} {
		_, err := NextPrerelease(Version{Major: 1}, "dev", "", []string{tag})
		require.ErrorContains(t, err, "overflow")
	}
}

func TestDailyPrereleaseUsesHighestNumericCounter(t *testing.T) {
	base := Version{Major: 1}
	tags := []string{"v1.0.0-dev.20261105.10", "1.0.0-dev.20261105.9", "1.0.0-dev.20261104.99"}
	next, err := NextPrerelease(base, "dev", "20261105", tags)
	require.NoError(t, err)
	assert.Equal(t, "1.0.0-dev.20261105.11", next.String())
	tags = append(tags, "1.0.0-dev.20261105.18446744073709551615")
	_, err = NextPrerelease(base, "dev", "20261105", tags)
	require.ErrorContains(t, err, "overflow")
}
