package services

import (
	"testing"
	"time"
)

func TestDaySummaryURL(t *testing.T) {
	day := time.Date(2026, time.December, 6, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		basePath string
		want     string
	}{
		{
			name:     "root deployment",
			basePath: "",
			want:     "/summary?from=2026-12-06&to=2026-12-07",
		},
		{
			name:     "subpath deployment",
			basePath: "/wakapi",
			want:     "/wakapi/summary?from=2026-12-06&to=2026-12-07",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := daySummaryURL(tt.basePath, day); got != tt.want {
				t.Fatalf("daySummaryURL() = %q, want %q", got, tt.want)
			}
		})
	}
}
