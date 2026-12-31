package service

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

type Access struct {
	sessions repo.SessionReader
	policies repo.PolicyReader
}

func NewAccess(sessions repo.SessionReader, policies repo.PolicyReader) *Access {
	return &Access{sessions, policies}
}

func (s *Access) Authorize(ctx context.Context, token string, meta spec.ClientMeta, object, action string) (spec.AccessScope, error) {
	var empty spec.AccessScope
	if token == "" || len(token) > 16384 {
		return empty, ecode.E("Authorize", ecode.ErrCodeUnauthorized, "", nil)
	}
	session, err := s.sessions.GetSession(ctx, token, meta)
	if err != nil {
		return empty, ecode.Wrap("Authorize", "", err)
	}
	if !session.Active {
		return empty, ecode.E("Authorize", ecode.ErrCodeUnauthorized, "", nil)
	}
	if session.Degraded {
		return empty, ecode.E("Authorize", ecode.ErrCodeIAMUnavailable, "", nil)
	}
	if session.Restricted != "" || session.StaleCredentials {
		return empty, ecode.E("Authorize", ecode.ErrCodeForbidden, "", nil)
	}
	scope := spec.AccessScope{ActorID: session.UserID, RequestID: meta.RequestID, ClientID: session.ClientID, AuthzVersion: session.AuthzVersion}
	if object == "" && action == "" {
		return scope, nil
	}
	if action == "manage" {
		age := time.Since(session.StrongAuthAt)
		if age < 0 || age > 5*time.Minute || !session.SameNetwork {
			return empty, ecode.E("Authorize", ecode.ErrCodeStrongAuthRequired, "", nil)
		}
	}
	query := spec.PolicyQuery{UserID: session.UserID, Object: object, Action: action}
	switch object {
	case "crm.communication", "crm.automation":
		query = pilotPolicy(session.UserID, object, action)
	case "crm.assistant":
		query = assistantPolicy(session.UserID, action)
	case "crm.intelligence":
		query = intelPolicy(session.UserID, action)
	case "crm.commerce", "crm.metrics", "crm.market":
		query = commercePolicy(session.UserID, object, action)
	case "crm.sales":
		query = salesPolicy(session.UserID, action)
	case "crm.relationship":
		if action == "read" {
			query.Fields = []string{"id", "orgID", "ownerID", "name", "from", "to", "kind", "ratioBPS", "participationScope", "startDate", "endDate", "discoveredAt", "state", "version", "proofVersion", "evidence", "history", "actorID", "requestID", "createdAt"}
		}
	case "crm.directory":
		if action == "read" {
			query.Fields = []string{"id", "orgID", "ownerID", "name", "code", "phone", "address", "source", "status", "version", "revisions", "qualifications", "operations", "affiliations", "roles"}
		}
	case "crm.contact":
		if action == "read" {
			query.Fields = []string{"id", "channel", "value", "purpose", "source", "preferred", "refused", "expiresAt", "version"}
		}
	case "crm.import":
		query = importPolicy(session.UserID, action)
	case "crm.responsibility":
		switch action {
		case "read":
			query.Fields = []string{"id", "resourceType", "resourceID", "orgID", "ownerID", "createdBy", "status", "version"}
		case "audit":
			query.Fields = []string{"version", "action", "orgID", "ownerID", "actorID", "requestID", "createdAt"}
		}
	}
	policy, err := s.policies.GetPolicy(ctx, query)
	if err != nil {
		return empty, ecode.Wrap("Authorize", "", err)
	}
	if !policy.Allowed {
		return empty, ecode.E("Authorize", ecode.ErrCodeForbidden, "", nil)
	}
	scope.All = slices.Contains(policy.Scopes, "all")
	// 运维数据是实例级的，没有可按个人或部门拆分的行。
	if (object == "crm.events" || object == "crm.tasks") && !scope.All {
		return empty, ecode.E("Authorize", ecode.ErrCodeForbidden, "", nil)
	}
	if slices.Contains(policy.Scopes, "org") || slices.Contains(policy.Scopes, "org_tree") {
		scope.OrgIDs = policy.OrgIDs
	}
	scope.Self = object != "crm.import" && action != "manage" && action != "audit" && slices.Contains(policy.Scopes, "self")
	if !scope.All && !scope.Self && len(scope.OrgIDs) == 0 {
		return empty, ecode.E("Authorize", ecode.ErrCodeForbidden, "", nil)
	}
	if object == "crm.communication" || object == "crm.automation" {
		if err := pilotPermissions(ctx, s.policies, &scope, object, action); err != nil {
			return empty, err
		}
	}
	if object == "crm.assistant" && action != "read" {
		scope.Read, err = salesGrant(ctx, s.policies, assistantPolicy(session.UserID, "read"))
		if err != nil {
			return empty, err
		}
	}
	if object == "crm.intelligence" {
		if err := intelPermissions(ctx, s.policies, &scope, action); err != nil {
			return empty, err
		}
	}
	if object == "crm.commerce" || object == "crm.metrics" || object == "crm.market" {
		if err := commercePermissions(ctx, s.policies, &scope, object, action); err != nil {
			return empty, err
		}
	}
	if object == "crm.sales" {
		if err := salesPermissions(ctx, s.policies, &scope, action); err != nil {
			return empty, err
		}
	}
	if object == "crm.relationship" {
		// 关系授权不能扩大主体和人员的可见范围。两次授权使用同一会话身份。
		dir, err := s.policies.GetPolicy(ctx, spec.PolicyQuery{UserID: session.UserID, Object: "crm.directory", Action: "read", Fields: []string{"id", "name"}})
		if err != nil {
			return empty, ecode.Wrap("AuthorizeDirectoryNodes", "", err)
		}
		if !dir.Allowed {
			return empty, denied()
		}
		nodes := spec.AccessScope{ActorID: session.UserID, All: slices.Contains(dir.Scopes, "all"), Self: slices.Contains(dir.Scopes, "self")}
		if slices.Contains(dir.Scopes, "org") || slices.Contains(dir.Scopes, "org_tree") {
			nodes.OrgIDs = dir.OrgIDs
		}
		if !nodes.All && !nodes.Self && len(nodes.OrgIDs) == 0 {
			return empty, denied()
		}
		scope.Directory = &nodes
	}
	return scope, nil
}

func importPolicy(user uuid.UUID, action string) spec.PolicyQuery {
	q := spec.PolicyQuery{UserID: user, Object: "crm.import", Action: action}
	if action == "read" || action == "review" || action == "commit" || action == "preview" {
		q.Fields = []string{"source", "batch", "raw", "businessID", "name", "code", "address", "phone", "result", "evidence"}
	}
	return q
}
