package service

import (
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

// 只识别带说话人标记的一条承诺。相对日期留给审核人，多个候选须人工选择。
func extractPromise(in *spec.SummaryInput, text string, call *entity.Communication) bool {
	for line := range strings.SplitSeq(text, "\n") {
		speaker, body, ok := strings.Cut(strings.TrimSpace(line), "：")
		if !ok {
			continue
		}
		var id uuid.UUID
		switch speaker {
		case "客户承诺":
			id = call.PersonID
		case "坐席承诺":
			id = call.OwnerID
		default:
			continue
		}
		if in.PromisorID != nil {
			return false
		}
		in.PromisorID = &id
		title, at, found := strings.Cut(body, "｜")
		in.Promise = strings.TrimSpace(title)
		if found {
			if t, err := time.Parse(time.RFC3339, strings.TrimSpace(at)); err == nil {
				in.DueAt = &t
			}
		}
	}
	return in.PromisorID != nil && required(in.Promise, 500)
}
