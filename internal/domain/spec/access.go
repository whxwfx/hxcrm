package spec

import (
	"time"

	"github.com/google/uuid"
)

type SessionView struct {
	ClientID         string
	AuthzVersion     int64
	Active           bool
	UserID           uuid.UUID
	SessionID        uuid.UUID
	Restricted       string
	Degraded         bool
	StaleCredentials bool
	SameNetwork      bool
	StrongAuthAt     time.Time
}

type PolicyQuery struct {
	UserID uuid.UUID
	Object string
	Action string
	Fields []string
}

type PolicyView struct {
	Allowed bool
	Scopes  []string
	OrgIDs  []uuid.UUID
}

// AccessScope 只能由服务端从 IAM 实时会话和策略生成。
type AccessScope struct {
	ClientID                            string
	AuthzVersion                        int64
	Sales, Commerce, Relations, Metrics *AccessScope
	// GraphBounds 在遍历关系时对每条边和每个端点额外叠加调用方范围。
	GraphBounds []*AccessScope
	// Directory 为关系查询附加的独立目录授权。业务主体与人员必须同时满足这两个范围。
	Directory *AccessScope
	// Contact 仅允许在独立授权内关联联系任务。
	Contact *AccessScope
	// Read 对销售动作叠加当前用户的销售读取范围。
	Read      *AccessScope
	ActorID   uuid.UUID
	RequestID string
	All       bool
	Self      bool
	OrgIDs    []uuid.UUID
}

type AppTokensView struct {
	AccessToken  string `json:"-"`
	RefreshToken string `json:"-"`
	ExpiresAt    time.Time
}

type LoginView struct {
	URL, State, Verifier string
}

type ProfileView struct {
	DisplayName string
	Application string
	Permissions []string
}
