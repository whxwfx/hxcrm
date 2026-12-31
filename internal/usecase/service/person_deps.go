package service

import (
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

type PersonLookup struct{ reader repo.PersonReader }

func NewPersonLookup(reader repo.PersonReader) *PersonLookup { return &PersonLookup{reader} }

type PersonEditor struct{ writer repo.PersonWriter }

func NewPersonEditor(writer repo.PersonWriter) *PersonEditor { return &PersonEditor{writer} }

type ContactLookup struct{ reader repo.ContactReader }

func NewContactLookup(reader repo.ContactReader) *ContactLookup { return &ContactLookup{reader} }

type ContactEditor struct{ writer repo.ContactWriter }

func NewContactEditor(writer repo.ContactWriter) *ContactEditor { return &ContactEditor{writer} }
