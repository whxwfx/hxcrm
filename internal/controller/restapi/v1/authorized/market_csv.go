package authorized

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
)

func csvCell[T any](v *T) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(*v)
}

func safeName(v string) string {
	if strings.IndexAny(strings.TrimSpace(v), "=+-@") == 0 || strings.IndexAny(v, "\t\r\n") == 0 {
		return "'" + v
	}
	return v
}

func writeMarketCSV(c *gin.Context, rows []entity.MarketRow) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{
		"snapshotID",
		"businessID",
		"name",
		"latitude",
		"longitude",
		"leads",
		"converted",
		"opportunities",
		"won",
		"lost",
		"paused",
		"signed",
		"signedSites",
		"covered",
		"liveSites",
		"churned",
		"currentValue",
		"baselineValue",
		"comparison",
		"currentEventID",
		"baselineEventID",
	})
	for _, r := range rows {
		_ = w.Write([]string{
			fmt.Sprint(r.SnapshotID),
			fmt.Sprint(r.BusinessID),
			safeName(r.Name),
			csvCell(r.Latitude),
			csvCell(r.Longitude),
			fmt.Sprint(r.Leads),
			fmt.Sprint(r.Converted),
			fmt.Sprint(r.Opportunities),
			fmt.Sprint(r.Won),
			fmt.Sprint(r.Lost),
			fmt.Sprint(r.Paused),
			fmt.Sprint(r.Signed),
			fmt.Sprint(r.SignedSites),
			fmt.Sprint(r.Covered),
			fmt.Sprint(r.LiveSites),
			fmt.Sprint(r.Churned),
			csvCell(r.CurrentValue),
			csvCell(r.BaselineValue),
			fmt.Sprint(r.Comparison),
			csvCell(r.CurrentEventID),
			csvCell(r.BaselineEventID),
		})
	}
	w.Flush()
	c.Header("Content-Disposition", "attachment; filename=market.csv")
	c.Data(200, "text/csv; charset=utf-8", buf.Bytes())
}
