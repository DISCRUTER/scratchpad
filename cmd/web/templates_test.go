package main

import (
	"testing"
	"time"

	"github.com/discruter/scratchpad/internal/assert"
)

func TestHumanDate(t *testing.T) {
	tests := []struct {
		name string
		tm   time.Time
		want string
	}{
		{
			name: "UTC",
			tm:   time.Date(2024, 3, 17, 10, 15, 0, 0, time.UTC),
			want: "17 Mar 2024 at 10:15",
		},
		{
			name: "Empty",
			tm:   time.Time{},
			want: "",
		},
		{
			name: "IST",
			tm:   time.Date(2026, 10, 10, 5, 30, 0, 0, time.FixedZone("IST", -1*(5*60*60+30*60))),
			want: "10 Oct 2026 at 11:00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hd := humanDate(tt.tm)
			assert.Equal(t, hd, tt.want)
		})
	}
}

func TestSnippetPreview(t *testing.T) {
	assert.Equal(t, snippetPreview("  hello\n\nworld  "), "hello world")
	long := "abcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijEXTRA"
	got := snippetPreview(long)
	assert.Equal(t, len([]rune(got)), 140)
	assert.StringContains(t, got, "…")
}

func TestExpiresHelpers(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	assert.Equal(t, expiresInFrom(now, now.Add(-5*time.Minute)), "Expiring")
	assert.Equal(t, expiresInFrom(now, now.Add(20*time.Minute)), "20m left")
	assert.Equal(t, expiresInFrom(now, now.Add(6*time.Hour)), "6h left")
	assert.Equal(t, expiresInFrom(now, now.Add(24*time.Hour)), "1d left")
	assert.Equal(t, expiresInFrom(now, now.Add(7*24*time.Hour)), "7d left")
	assert.Equal(t, expiresInFrom(now, now.Add(365*24*time.Hour)), "1y left")

	assert.Equal(t, expiryTierFrom(now, now.Add(24*time.Hour)), "soon")
	assert.Equal(t, expiryTierFrom(now, now.Add(7*24*time.Hour)), "week")
	assert.Equal(t, expiryTierFrom(now, now.Add(365*24*time.Hour)), "long")
}

func TestNoteTint(t *testing.T) {
	assert.Equal(t, noteTint(0), "canary")
	assert.Equal(t, noteTint(1), "ivory")
	assert.Equal(t, noteTint(2), "peach")
	assert.Equal(t, noteTint(3), "canary")
}
