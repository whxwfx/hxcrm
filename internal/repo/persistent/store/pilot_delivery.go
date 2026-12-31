package store

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

var errObsoleteRule = errors.New("rule inputs superseded")

func (s *CommunicationStore) Reserve(ctx context.Context, g spec.PilotScope, v *entity.Communication) (*spec.DeliveryInput, error) {
	var input spec.DeliveryInput
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if v.RuleID != nil {
			if err := checkRuleDelivery(tx, g, v); err != nil {
				if errors.Is(err, errObsoleteRule) {
					v.State = "cancelled"
					v.Version++
					v.Result = "superseded"
					return updateComm(tx, g.Access, v, "cancel", v.Result)
				}
				return err
			}
		}
		c, err := contactFor(tx, *g.Comm, v)
		if err != nil {
			return err
		}
		if _, err = contactFor(tx, g.Access, v); err != nil {
			return err
		}
		var cur entity.Communication
		if err := commRows(tx, g.Access).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND version=? AND state IN ('queued','failed')", v.ID, v.Version).Take(&cur).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return conflict()
			}
			return err
		}
		input = spec.DeliveryInput{ID: v.ID, Channel: v.Channel, Account: v.Account, Destination: c.Value, Body: v.Body}
		v.Version++
		v.Attempts++
		v.State = "unknown"
		v.Result = "reserved"
		return updateComm(tx, g.Access, v, "reserve", "")
	})
	if err == nil && v.State == "cancelled" {
		return nil, conflict()
	}
	return &input, directoryError(err)
}
