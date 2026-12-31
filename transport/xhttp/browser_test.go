package xhttp

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestTwoWeekVersion(t *testing.T) {
	date := func(year int, month time.Month, day int) time.Time {
		return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	}
	chrome, now := date(2026, 9, 8), date(2026, 12, 22) // Chrome 160 is stable
	require.Equal(t, 159, twoWeekVersion(153, chrome, now, 0))
	require.Equal(t, 156, twoWeekVersion(153, chrome, now, 0.999))
	require.Equal(t, 153, twoWeekVersion(153, chrome, chrome, 0.5))
	require.Equal(t, 153, twoWeekVersion(153, chrome, date(1970, 1, 1), 0.5)) // no clock
}

func TestDefaultUserAgent(t *testing.T) {
	header := (&Config{DefaultUserAgent: "firefox"}).GetRequestHeader()
	require.Equal(t, FirefoxUA, header.Get("User-Agent"))
	require.Equal(t, "en-US,en;q=0.9", header.Get("Accept-Language"))
	for _, name := range []string{"DNT", "Priority", "Sec-CH-UA"} { // Firefox does not send them with a fetch
		require.NotContains(t, header, name)
	}

	require.Equal(t, SafariUA, (&Config{DefaultUserAgent: "safari"}).GetRequestHeader().Get("User-Agent"))
	require.Equal(t, ChromeUA, (&Config{}).GetRequestHeader().Get("User-Agent"))

	custom := &Config{Headers: map[string]string{"user-agent": "custom"}, DefaultUserAgent: "firefox"}
	require.Equal(t, "custom", custom.GetRequestHeader().Get("User-Agent"))
}
