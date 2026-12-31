package service

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

type CallRecords struct {
	c repo.CommunicationStore
	m repo.CallStore
	p repo.PolicyReader
	b repo.ChannelBridge
}

func NewCallRecords(c repo.CommunicationStore, m repo.CallStore, p repo.PolicyReader, b repo.ChannelBridge) *CallRecords {
	return &CallRecords{c, m, p, b}
}

func recordingView(v *entity.CallRecording) *spec.RecordingView {
	return &spec.RecordingView{CommunicationID: v.CommunicationID, State: v.State, Version: v.Version, ExpiresAt: v.ExpiresAt}
}
func (s *CallRecords) Record(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.RecordingInput) (*spec.RecordingView, error) {
	days := s.b.Settings().RetentionDays
	if days <= 0 {
		return nil, ecode.E("RecordingDisabled", ecode.ErrCodePrecondition, "", nil)
	}
	if !required(in.Consent, 500) || len(in.Audio) == 0 || len(in.Audio) > 4<<20 {
		return nil, invalid()
	}
	v := &entity.CallRecording{CommunicationID: id, Consent: in.Consent, Audio: in.Audio, State: "recorded", Version: 1, ExpiresAt: time.Now().UTC().AddDate(0, 0, days), ActorID: a.ActorID, RequestID: a.RequestID}
	return recordingView(v), ecode.Wrap("RecordCall", "", s.m.Insert(ctx, a, v))
}
func (s *CallRecords) Transcript(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.TranscriptInput) (*spec.RecordingView, error) {
	if in.Version < 1 || !slices.Contains([]string{"failed", "manual", "transcribed"}, in.State) || !required(in.Text, 30000) {
		return nil, invalid()
	}
	v, err := s.m.Recording(ctx, a, id)
	if err != nil {
		return nil, ecode.Wrap("ReadRecording", "", err)
	}
	if v.Version != in.Version || v.State != "recorded" && v.State != "failed" {
		return nil, stale()
	}
	v.Version++
	v.State = in.State
	note := ""
	if in.State == "failed" {
		if !required(in.Text, 250) {
			return nil, invalid()
		}
		note = in.Text
	} else {
		v.Transcript = in.Text
	}
	return recordingView(v), ecode.Wrap("Transcribe", "", s.m.UpdateVersion(ctx, a, v, note))
}
func (s *CallRecords) Play(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.RecordingView, error) {
	v, err := s.m.Recording(ctx, a, id)
	if err != nil {
		return nil, ecode.Wrap("Playback", "", err)
	}
	out := recordingView(v)
	out.Audio = v.Audio
	return out, nil
}
func (s *CallRecords) Export(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.RecordingView, error) {
	v, err := s.m.Recording(ctx, a, id)
	if err != nil {
		return nil, ecode.Wrap("Export", "", err)
	}
	out := recordingView(v)
	out.Audio = v.Audio
	out.Transcript = v.Transcript
	return out, nil
}
func (s *CallRecords) Erase(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.PilotDecisionInput) (*spec.RecordingView, error) {
	if !decision(in) || in.Action != "erase" {
		return nil, invalid()
	}
	v, err := s.m.Recording(ctx, a, id)
	if err != nil {
		return nil, ecode.Wrap("EraseCall", "", err)
	}
	if v.Version != in.Version {
		return nil, stale()
	}
	v.Version++
	v.State = "erased"
	return recordingView(v), ecode.Wrap("EraseCall", "", s.m.UpdateVersion(ctx, a, v, in.Note))
}
func (s *CallRecords) Draft(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.SummaryInput) (*entity.CallSummary, error) {
	var version int64
	if in.FromTranscript {
		if in.Promise != "" || in.PromisorID != nil || in.DueAt != nil {
			return nil, invalid()
		}
		grant, err := pilotGrant(ctx, s.p, a, "crm.communication", "transcribe")
		if err != nil {
			return nil, err
		}
		call, err := s.c.Get(ctx, a, id)
		if err != nil {
			return nil, ecode.Wrap("SummaryCall", "", err)
		}
		rec, err := s.m.Recording(ctx, *grant, id)
		if err != nil {
			return nil, ecode.Wrap("SummaryTranscript", "", err)
		}
		if rec.State != "manual" && rec.State != "transcribed" {
			return nil, stale()
		}
		if !extractPromise(&in, rec.Transcript, call) {
			return nil, invalid()
		}
		version = rec.Version
	}
	if !required(in.Content, 4000) || !validText(in.Promise, 500) || in.Promise == "" && (in.PromisorID != nil || in.DueAt != nil) || in.Promise != "" && (!required(in.Promise, 500) || in.PromisorID == nil) {
		return nil, invalid()
	}
	v := &entity.CallSummary{TranscriptVersion: version, ID: uuid.New(), CommunicationID: id, Content: in.Content, Promise: in.Promise, PromisorID: in.PromisorID, DueAt: in.DueAt, State: "draft", Version: 1, ActorID: a.ActorID, RequestID: a.RequestID}
	return v, ecode.Wrap("CallDraft", "", s.m.InsertSummary(ctx, a, v))
}
func (s *CallRecords) Summary(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*entity.CallSummary, error) {
	v, err := s.m.Summary(ctx, a, id)
	return v, ecode.Wrap("CallSummary", "", err)
}
func (s *CallRecords) Decide(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.SummaryDecisionInput) (*entity.CallSummary, error) {
	if !required(in.Note, 500) || in.Version < 1 || in.Action != "approve" && in.Action != "reject" {
		return nil, invalid()
	}
	summaryScope, err := pilotGrant(ctx, s.p, a, "crm.communication", "summary")
	if err != nil {
		return nil, err
	}
	if _, err := s.Summary(ctx, *summaryScope, id); err != nil {
		return nil, err
	}
	v, err := s.Summary(ctx, a, id)
	if err != nil {
		return nil, err
	}
	if v.ActorID == a.ActorID {
		return nil, denied()
	}
	if v.State != "draft" || v.Version != in.Version {
		return nil, stale()
	}
	g := spec.PilotScope{Access: a}
	var task *entity.SalesTask
	if in.Action == "approve" && v.Promise != "" {
		if in.DueAt != nil {
			v.DueAt = in.DueAt
		}
		if v.DueAt == nil || !v.DueAt.After(time.Now()) {
			return nil, invalid()
		}
		g.Follow, err = followGrant(ctx, s.p, a)
		if err != nil {
			return nil, err
		}
		task = &entity.SalesTask{ID: uuid.New(), Kind: "todo", Title: v.Promise, DueAt: *v.DueAt, RemindAt: *v.DueAt, State: "open", Version: 1}
	} else if in.DueAt != nil {
		return nil, invalid()
	}
	v.State = "rejected"
	if in.Action == "approve" {
		v.State = "approved"
	}
	v.Version++
	v.ReviewedBy = &a.ActorID
	return v, ecode.Wrap("ReviewSummary", "", s.m.UpdateSummary(ctx, g, v, task, in.Note))
}
