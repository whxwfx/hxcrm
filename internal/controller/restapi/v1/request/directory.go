package request

import (
	"time"

	"github.com/google/uuid"
)

type CreateBusiness struct {
	OrgID    uuid.UUID `json:"orgID" binding:"required"`
	Name     string    `json:"name" binding:"required"`
	Code     string    `json:"code"`
	Address  string    `json:"address"`
	Phone    string    `json:"phone"`
	Evidence string    `json:"evidence" binding:"required"`
}

type EditBusiness struct {
	Name     *string `json:"name"`
	Address  *string `json:"address"`
	Phone    *string `json:"phone"`
	Evidence string  `json:"evidence" binding:"required"`
	Version  int64   `json:"version" binding:"required"`
	Cancel   bool    `json:"cancel"`
}

type Qualification struct {
	Kind       string  `json:"kind" binding:"required"`
	Number     string  `json:"number" binding:"required"`
	Evidence   string  `json:"evidence" binding:"required"`
	ValidFrom  string  `json:"validFrom" binding:"required" format:"date"`
	ValidUntil *string `json:"validUntil" format:"date"`
}

type Location struct {
	OrgID   uuid.UUID `json:"orgID" binding:"required"`
	Name    string    `json:"name" binding:"required"`
	Address string    `json:"address" binding:"required"`
}

type Operation struct {
	BusinessID uuid.UUID `json:"businessID" binding:"required"`
	StartDate  string    `json:"startDate" binding:"required" format:"date"`
	EndDate    *string   `json:"endDate" format:"date"`
	Evidence   string    `json:"evidence" binding:"required"`
}

type EndPeriod struct {
	EndDate string `json:"endDate" binding:"required" format:"date"`
}

type Person struct {
	OrgID  uuid.UUID `json:"orgID" binding:"required"`
	Name   string    `json:"name" binding:"required"`
	Source string    `json:"source" binding:"required"`
}

type Affiliation struct {
	BusinessID uuid.UUID `json:"businessID" binding:"required"`
	StartDate  string    `json:"startDate" binding:"required" format:"date"`
	EndDate    *string   `json:"endDate" format:"date"`
	Department string    `json:"department"`
	Title      string    `json:"title" binding:"required"`
	Evidence   string    `json:"evidence" binding:"required"`
}

type DecisionRole struct {
	BusinessLine string `json:"businessLine" binding:"required"`
	Role         string `json:"role" binding:"required"`
	Evidence     string `json:"evidence" binding:"required"`
}

type Contact struct {
	Channel   string    `json:"channel" binding:"required" enums:"phone,sms,email,wechat"`
	Value     string    `json:"value" binding:"required"`
	Source    string    `json:"source" binding:"required"`
	Purpose   string    `json:"purpose" binding:"required"`
	Preferred bool      `json:"preferred"`
	Refused   bool      `json:"refused"`
	ExpiresAt time.Time `json:"expiresAt" binding:"required"`
}

type Preference struct {
	Preferred bool  `json:"preferred"`
	Refused   bool  `json:"refused"`
	Version   int64 `json:"version" binding:"required"`
}

type Source struct {
	OrgID      uuid.UUID         `json:"orgID" binding:"required"`
	Name       string            `json:"name" binding:"required"`
	Permission string            `json:"permission" binding:"required"`
	Purpose    string            `json:"purpose" binding:"required"`
	Mapping    map[string]string `json:"mapping" binding:"required"`
	ExpiresAt  time.Time         `json:"expiresAt" binding:"required"`
}

type Preview struct {
	SourceID    uuid.UUID           `json:"sourceID" binding:"required"`
	CollectedAt time.Time           `json:"collectedAt" binding:"required"`
	Rows        []map[string]string `json:"rows" binding:"required"`
}

type Review struct {
	RowNo      int        `json:"rowNo" binding:"required"`
	Decision   string     `json:"decision" binding:"required" enums:"skip,link,apply,create"`
	Evidence   string     `json:"evidence" binding:"required"`
	BusinessID *uuid.UUID `json:"businessID"`
	Version    int64      `json:"version"`
}
