package service

import (
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

type BusinessLookup struct{ reader repo.BusinessReader }

func NewBusinessLookup(reader repo.BusinessReader) *BusinessLookup { return &BusinessLookup{reader} }

type BusinessEditor struct {
	reader repo.BusinessReader
	writer repo.BusinessWriter
}

func NewBusinessEditor(reader repo.BusinessReader, writer repo.BusinessWriter) *BusinessEditor {
	return &BusinessEditor{reader, writer}
}

type LocationLookup struct{ reader repo.LocationReader }

func NewLocationLookup(reader repo.LocationReader) *LocationLookup { return &LocationLookup{reader} }

type LocationEditor struct{ writer repo.LocationWriter }

func NewLocationEditor(writer repo.LocationWriter) *LocationEditor { return &LocationEditor{writer} }
