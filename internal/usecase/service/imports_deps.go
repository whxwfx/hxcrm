package service

import (
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

type SourceSetup struct{ writer repo.ImportSourceWriter }

func NewSourceSetup(writer repo.ImportSourceWriter) *SourceSetup { return &SourceSetup{writer} }

type ImportLookup struct {
	sources repo.ImportSourceReader
	reader  repo.ImportReader
}

func NewImportLookup(sources repo.ImportSourceReader, reader repo.ImportReader) *ImportLookup {
	return &ImportLookup{sources, reader}
}

type ImportSubmission struct {
	sources repo.ImportSourceReader
	matcher repo.ImportMatcher
	writer  repo.ImportWriter
}

func NewImportSubmission(sources repo.ImportSourceReader, matcher repo.ImportMatcher, writer repo.ImportWriter) *ImportSubmission {
	return &ImportSubmission{sources, matcher, writer}
}

type ImportReview struct {
	reader  repo.ImportReader
	sources repo.ImportSourceReader
	matcher repo.ImportMatcher
	writer  repo.ImportReviewWriter
}

func NewImportReview(reader repo.ImportReader, sources repo.ImportSourceReader, matcher repo.ImportMatcher, writer repo.ImportReviewWriter) *ImportReview {
	return &ImportReview{reader, sources, matcher, writer}
}

type ImportRecovery struct{ store repo.ImportRollback }

func NewImportRecovery(store repo.ImportRollback) *ImportRecovery { return &ImportRecovery{store} }

type ImportWorker struct {
	queue    repo.ImportQueue
	matcher  repo.ImportMatcher
	policies repo.PolicyReader
	users    repo.UserStatusReader
}

func NewImportWorker(queue repo.ImportQueue, matcher repo.ImportMatcher, policies repo.PolicyReader, users repo.UserStatusReader) *ImportWorker {
	return &ImportWorker{queue, matcher, policies, users}
}
