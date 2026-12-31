package store

import "gorm.io/gorm"

type SalesLineStore struct{ db *gorm.DB }

func NewSalesLineStore(db *gorm.DB) *SalesLineStore { return &SalesLineStore{db} }

type LeadStore struct{ db *gorm.DB }

func NewLeadStore(db *gorm.DB) *LeadStore { return &LeadStore{db} }

type OpportunityStore struct{ db *gorm.DB }

func NewOpportunityStore(db *gorm.DB) *OpportunityStore { return &OpportunityStore{db} }

type CustomerStore struct{ db *gorm.DB }

func NewCustomerStore(db *gorm.DB) *CustomerStore { return &CustomerStore{db} }

type SalesMemberStore struct{ db *gorm.DB }

func NewSalesMemberStore(db *gorm.DB) *SalesMemberStore { return &SalesMemberStore{db} }

type ActivityStore struct{ db *gorm.DB }

func NewActivityStore(db *gorm.DB) *ActivityStore { return &ActivityStore{db} }

type AttachmentStore struct{ db *gorm.DB }

func NewAttachmentStore(db *gorm.DB) *AttachmentStore { return &AttachmentStore{db} }

type SalesTaskStore struct{ db *gorm.DB }

func NewSalesTaskStore(db *gorm.DB) *SalesTaskStore { return &SalesTaskStore{db} }

type WorkbenchStore struct{ db *gorm.DB }

func NewWorkbenchStore(db *gorm.DB) *WorkbenchStore { return &WorkbenchStore{db} }

type NoticeStore struct{ db *gorm.DB }

func NewNoticeStore(db *gorm.DB) *NoticeStore { return &NoticeStore{db} }

type ReminderStore struct{ db *gorm.DB }

func NewReminderStore(db *gorm.DB) *ReminderStore { return &ReminderStore{db} }
