package service

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *ProductCatalog) Create(ctx context.Context, a spec.AccessScope, in spec.ProductInput) (uuid.UUID, error) {
	if !orgGrant(in.OrgID, &a, a.Read) {
		return uuid.Nil, denied()
	}
	if in.LineID == uuid.Nil || !required(in.Name, 120) || !required(in.Unit, 40) || len(in.Currency) != 3 || in.PriceCents <= 0 {
		return uuid.Nil, invalid()
	}
	for _, r := range in.Currency {
		if r < 'A' || r > 'Z' {
			return uuid.Nil, invalid()
		}
	}
	p := entity.Product{
		ID:         uuid.New(),
		OrgID:      in.OrgID,
		LineID:     in.LineID,
		Name:       strings.TrimSpace(in.Name),
		Unit:       in.Unit,
		Currency:   in.Currency,
		PriceCents: in.PriceCents,
		ActorID:    a.ActorID,
		RequestID:  a.RequestID,
	}
	return p.ID, ecode.Wrap("CreateProduct", "", s.db.Insert(ctx, a, &p))
}

func (s *QuoteBook) Create(ctx context.Context, a spec.AccessScope, in spec.QuoteInput) (uuid.UUID, error) {
	if in.BusinessID == uuid.Nil ||
		in.LineID == uuid.Nil ||
		!required(in.Note, 1000) ||
		!in.ValidUntil.After(time.Now()) ||
		len(in.Items) == 0 ||
		len(in.Items) > 100 {
		return uuid.Nil, invalid()
	}
	v := spec.QuoteView{Quote: entity.Quote{ID: uuid.New(), OwnerID: a.ActorID, BusinessID: in.BusinessID, LineID: in.LineID, OpportunityID: in.OpportunityID, PreviousID: in.PreviousID, Revision: 1, Note: in.Note, ValidUntil: in.ValidUntil, RequestID: a.RequestID}}
	seen := map[uuid.UUID]bool{}
	for _, x := range in.Items {
		if x.ProductID == uuid.Nil || seen[x.ProductID] || x.Quantity <= 0 || x.UnitCents <= 0 || x.UnitCents > (math.MaxInt64-v.Quote.TotalCents)/x.Quantity {
			return uuid.Nil, invalid()
		}
		seen[x.ProductID] = true
		v.Quote.TotalCents += x.UnitCents * x.Quantity
		v.Items = append(v.Items, entity.QuoteItem{QuoteID: v.Quote.ID, ProductID: x.ProductID, Quantity: x.Quantity, UnitCents: x.UnitCents})
	}
	return v.Quote.ID, ecode.Wrap("CreateQuote", "", s.db.Insert(ctx, a, &v))
}
