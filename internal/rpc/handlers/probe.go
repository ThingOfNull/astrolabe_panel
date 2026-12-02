package handlers

import (
	"context"
	"encoding/json"
	"time"

	"astrolabe/internal/probe"
	"astrolabe/internal/rpc"
	"astrolabe/internal/store/models"
)

// RegisterProbe exposes probe RPC.
//
// With SSE push (probe.changed) now available, the list endpoint remains only
// as a bootstrap call: clients fetch the full set on first load and then
// consume delta events instead of polling.
func RegisterProbe(reg *rpc.Registry, sc *probe.Scheduler) {
	reg.Register("probe.status", probeStatus(sc))
	reg.Register("probe.check", probeCheck(sc))
}

type probeStatusParams struct {
	WidgetIDs []int64 `json:"widget_ids"`
}

type probeStatusResult struct {
	Items []models.ProbeStatus `json:"items"`
}

func probeStatus(sc *probe.Scheduler) rpc.HandlerFn {
	return func(ctx context.Context, raw json.RawMessage) (any, error) {
		p := probeStatusParams{}
		if len(raw) > 0 && string(raw) != "null" {
			if err := json.Unmarshal(raw, &p); err != nil {
				return nil, rpc.NewError(rpc.CodeInvalidParams, err.Error(), nil)
			}
		}
		items, err := sc.ListStatuses(ctx, p.WidgetIDs)
		if err != nil {
			return nil, rpc.NewAppError(rpc.ErrCodeInternal, err.Error())
		}
		return probeStatusResult{Items: items}, nil
	}
}

type probeCheckParams struct {
	WidgetID   *int64 `json:"widget_id"`
	URL        string `json:"url"`
	Type       string `json:"type"`
	Host       string `json:"host"`
	TimeoutSec int    `json:"timeout_sec"`
}

func probeCheck(sc *probe.Scheduler) rpc.HandlerFn {
	return func(ctx context.Context, raw json.RawMessage) (any, error) {
		var p probeCheckParams
		if len(raw) > 0 && string(raw) != "null" {
			if err := json.Unmarshal(raw, &p); err != nil {
				return nil, rpc.NewError(rpc.CodeInvalidParams, err.Error(), nil)
			}
		}
		// Ad-hoc probe without saving to DB (used by edit modal / admin link tester).
		if p.URL != "" || p.Host != "" {
			tmo := 4 * time.Second
			if p.TimeoutSec > 0 && p.TimeoutSec <= 30 {
				tmo = time.Duration(p.TimeoutSec) * time.Second
			}
			res := probe.Probe(ctx, probe.Spec{
				Type:    p.Type,
				URL:     p.URL,
				Host:    p.Host,
				Timeout: tmo,
			})
			return res, nil
		}
		// Single widget immediate probe.
		if p.WidgetID != nil && *p.WidgetID > 0 {
			row, res, err := sc.ProbeWidgetNow(ctx, *p.WidgetID)
			if err != nil {
				return nil, mapStoreErr(err)
			}
			return map[string]any{
				"item":        row,
				"status_code": res.StatusCode,
				"error":       res.Error,
			}, nil
		}
		// All enabled link widgets immediate probe.
		items, err := sc.ProbeAllNow(ctx)
		if err != nil {
			return nil, rpc.NewAppError(rpc.ErrCodeInternal, err.Error())
		}
		return probeStatusResult{Items: items}, nil
	}
}
