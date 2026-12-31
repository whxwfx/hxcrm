package service

import (
	"context"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

var intelHost = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)+$`)

func (s *IntelSources) Create(ctx context.Context, a spec.AccessScope, in spec.IntelSourceInput) (uuid.UUID, error) {
	if !orgGrant(in.OrgID, &a, a.Read) {
		return uuid.Nil, denied()
	}
	host := strings.ToLower(strings.TrimSpace(in.Host))
	if len(host) > 253 || !intelHost.MatchString(host) || !required(in.Name, 120) || !required(in.License, 500) ||
		(in.Kind != "official" && in.Kind != "reference") || in.ExpiresAt != nil && !in.ExpiresAt.After(time.Now()) {
		return uuid.Nil, invalid()
	}
	v := entity.IntelSource{ID: uuid.New(), OrgID: in.OrgID, Name: strings.TrimSpace(in.Name), Host: host, Kind: in.Kind,
		License: in.License, ExpiresAt: in.ExpiresAt, ActorID: a.ActorID, RequestID: a.RequestID}
	return v.ID, ecode.Wrap("IntelSource", "", s.db.Insert(ctx, a, &v))
}

func (s *IntelSources) Disable(ctx context.Context, a spec.AccessScope, id uuid.UUID) error {
	return ecode.Wrap("DisableIntelSource", "", s.db.Disable(ctx, a, id))
}

func intelKeywords(words []string) ([]string, error) {
	if len(words) == 0 || len(words) > 20 {
		return nil, invalid()
	}
	result := make([]string, 0, len(words))
	for _, word := range words {
		word = strings.ToLower(strings.TrimSpace(word))
		if !required(word, 60) {
			return nil, invalid()
		}
		result = append(result, word)
	}
	slices.Sort(result)
	return slices.Compact(result), nil
}

func (s *IntelSubscriptions) Create(ctx context.Context, a spec.AccessScope, in spec.IntelSubscriptionInput) (uuid.UUID, error) {
	if !orgGrant(in.OrgID, &a, a.Read) {
		return uuid.Nil, denied()
	}
	words, err := intelKeywords(in.Keywords)
	if err != nil || !required(in.Region, 80) || !required(in.Industry, 80) || in.LineID == uuid.Nil {
		return uuid.Nil, invalid()
	}
	v := entity.IntelSubscription{ID: uuid.New(), OrgID: in.OrgID, LineID: in.LineID, UserID: a.ActorID, SourceID: in.SourceID,
		Region: strings.TrimSpace(in.Region), Industry: strings.TrimSpace(in.Industry), Keywords: words, RequestID: a.RequestID}
	return v.ID, ecode.Wrap("IntelSubscription", "", s.db.Insert(ctx, a, &v))
}

func (s *IntelSubscriptions) Cancel(ctx context.Context, a spec.AccessScope, id uuid.UUID) error {
	return ecode.Wrap("CancelIntelSubscription", "", s.db.Cancel(ctx, a, id))
}

func (s *IntelInbox) SetRead(ctx context.Context, a spec.AccessScope, id uuid.UUID) error {
	return ecode.Wrap("ReadIntelNotice", "", s.db.SetRead(ctx, a, id))
}

func (s *IntelEvents) Record(ctx context.Context, a spec.AccessScope, in spec.IntelArticleInput) (*spec.IntelReceiptView, error) {
	words, err := intelKeywords(in.Keywords)
	if err != nil || in.SourceID == uuid.Nil || in.LineID == uuid.Nil || in.Original == nil || in.Revision < 1 ||
		!required(in.ExternalID, 150) || !required(in.Issuer, 160) || !required(in.DocumentNo, 160) ||
		!required(in.Title, 300) || !required(in.Body, 100000) || !required(in.Region, 80) || !required(in.Link, 2048) ||
		in.PublishedAt.IsZero() || in.PublishedAt.After(time.Now()) || in.EffectiveAt != nil && in.EffectiveAt.IsZero() {
		return nil, invalid()
	}
	if (in.Kind != "formal" && in.Kind != "consultation") ||
		(in.Kind == "consultation" && in.EffectiveAt != nil) || (*in.Original && in.Kind == "formal" && in.EffectiveAt == nil) {
		return nil, invalid()
	}
	u, err := url.Parse(in.Link)
	if err != nil || u.Scheme != "https" || u.User != nil || !intelHost.MatchString(strings.ToLower(u.Host)) || u.Fragment != "" {
		return nil, invalid()
	}
	if *in.Original {
		text := strings.ToLower(in.Title + "\n" + in.Body)
		for _, w := range words {
			if !strings.Contains(text, w) {
				return nil, invalid()
			}
		}
	}
	// 按发文机关和稳定文号归并，同名文件和转载标题都不能充当文号。
	e := entity.IntelEvent{ID: uuid.New(), Issuer: strings.Join(strings.Fields(in.Issuer), " "),
		DocumentNo: strings.ToUpper(strings.Join(strings.Fields(in.DocumentNo), " "))}
	v := entity.IntelArticle{ID: uuid.New(), SourceID: in.SourceID, ExternalID: strings.TrimSpace(in.ExternalID),
		Link: in.Link, Title: in.Title, Body: in.Body, Kind: in.Kind, Original: *in.Original, Revision: in.Revision,
		LineID: in.LineID, Region: strings.TrimSpace(in.Region), Keywords: words, ActorID: a.ActorID, RequestID: a.RequestID,
		PublishedAt: in.PublishedAt.UTC().Truncate(time.Microsecond)}
	if in.EffectiveAt != nil {
		effective := in.EffectiveAt.UTC().Truncate(time.Microsecond)
		v.EffectiveAt = &effective
	}
	out, err := s.db.InsertArticle(ctx, a, strings.ToLower(u.Host), &e, &v)
	return out, ecode.Wrap("RecordIntelArticle", "", err)
}

func (s *IntelEvents) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.IntelEventView, error) {
	v, err := s.db.Get(ctx, a, id)
	if err != nil {
		return nil, ecode.Wrap("IntelEvent", "", err)
	}
	v.CurrentID = v.CurrentAt(time.Now())
	return v, nil
}
