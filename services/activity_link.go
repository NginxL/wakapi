package services

import (
	"fmt"
	"net/url"
	"time"
)

// daySummaryURL links a chart cell to the summary for that calendar day.
// The upper bound is exclusive, so it uses the following day at midnight.
func daySummaryURL(basePath string, day time.Time) string {
	from := day.Format("2006-01-02")
	to := day.AddDate(0, 0, 1).Format("2006-01-02")
	query := url.Values{"from": {from}, "to": {to}}
	return fmt.Sprintf("%s/summary?%s", basePath, query.Encode())
}
