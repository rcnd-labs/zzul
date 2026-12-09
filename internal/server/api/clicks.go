package api

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/service/click"
	"github.com/gtcheols/rcnd-zzul/internal/service/link"
)

type clickRequest struct {
	Items []struct {
		ShortURL      string    `json:"short_url"`
		Clicks        int64     `json:"clicks"`
		LastClickedAt time.Time `json:"last_clicked_at"`
	} `json:"items"`
}

// reportClicks 는 ReportClicks 이다. 알 수 없는 항목은 버린다.
func reportClicks(c *echo.Context, d Deps, key model.APIKey) error {
	var req clickRequest
	if err := decodeLimit(c, &req, maxBatchBodyBytes); err != nil {
		return err
	}
	if len(req.Items) > click.MaxItems {
		return model.NewError(model.CodeBadRequest, "items must have at most 1000 entries", nil)
	}
	reports := make([]click.Report, 0, len(req.Items))
	for _, item := range req.Items {
		u, ok := link.ParseWebURL(item.ShortURL)
		if !ok {
			continue
		}
		reports = append(reports, click.Report{Host: link.Host(u), Code: u.Path, Clicks: item.Clicks, Last: item.LastClickedAt})
	}
	if err := d.Clicks.Add(c.Request().Context(), key, reports); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}
