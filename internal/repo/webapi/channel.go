package webapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/config"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type ChannelBridge struct {
	settings  spec.ChannelSettings
	base, key string
	client    *http.Client
}

func NewChannelBridge(c *config.Config) *ChannelBridge {
	cfg := c.Channel
	return &ChannelBridge{settings: spec.ChannelSettings{Account: cfg.Account, Channels: strings.Split(cfg.Channels, ","), RetentionDays: cfg.RetentionDays}, base: strings.TrimRight(cfg.BaseURL, "/"), key: cfg.APIKey, client: &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func (b *ChannelBridge) Settings() spec.ChannelSettings { return b.settings }
func (b *ChannelBridge) Send(ctx context.Context, in spec.DeliveryInput) spec.DeliveryView {
	if in.Account != b.settings.Account || !slices.Contains(b.settings.Channels, in.Channel) {
		return spec.DeliveryView{State: "unknown"}
	}
	body, _ := json.Marshal(map[string]string{"id": in.ID.String(), "account": in.Account, "channel": in.Channel, "destination": in.Destination, "body": in.Body})
	return b.call(ctx, in.ID, "POST", body)
}
func (b *ChannelBridge) Lookup(ctx context.Context, id uuid.UUID) spec.DeliveryView {
	return b.call(ctx, id, "GET", nil)
}
func (b *ChannelBridge) call(ctx context.Context, id uuid.UUID, method string, body []byte) spec.DeliveryView {
	unknown := spec.DeliveryView{State: "unknown"}
	if b.base == "" {
		return unknown
	}
	url := b.base + "/deliveries"
	if method == "GET" {
		url += "/" + id.String()
	}
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		return unknown
	}
	req.Header.Set("Authorization", "Bearer "+b.key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", id.String())
	res, err := b.client.Do(req)
	if err != nil {
		return unknown
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return unknown
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 8193))
	var reply struct {
		ID             uuid.UUID
		State, Receipt string
	}
	if err != nil || len(raw) > 8192 || json.Unmarshal(raw, &reply) != nil || reply.ID != id {
		return unknown
	}
	if reply.State == "failed" {
		return spec.DeliveryView{State: "failed"}
	}
	if reply.State != "sent" || strings.TrimSpace(reply.Receipt) == "" || len(reply.Receipt) > 160 || strings.ContainsAny(reply.Receipt, "\r\n\x00") {
		return unknown
	}
	return spec.DeliveryView{State: "sent", Receipt: reply.Receipt}
}
