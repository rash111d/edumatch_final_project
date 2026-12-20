package entities

import (
	"time"

	"gorm.io/gorm"
)

type ProjectStatus string

const (
	ProjectStatusOpen       ProjectStatus = "open"
	ProjectStatusInProgress ProjectStatus = "in_progress"
	ProjectStatusCompleted  ProjectStatus = "completed"
	ProjectStatusArchived   ProjectStatus = "archived"
)

type ApplicationStatus string

const (
	ApplicationStatusPending  ApplicationStatus = "pending"
	ApplicationStatusAccepted ApplicationStatus = "accepted"
	ApplicationStatusRejected ApplicationStatus = "rejected"
)

type MemberRole string

const (
	MemberRoleCreator MemberRole = "creator"
	MemberRoleMember  MemberRole = "member"
)

type UserRole string

const (
	UserRoleStudent       UserRole = "student"
	UserRoleProjectAuthor UserRole = "project_author"
	UserRoleCurator       UserRole = "curator"
	UserRoleAdmin         UserRole = "admin"
)

type VerificationSource string

const (
	VerificationGitHub      VerificationSource = "github"
	VerificationPortfolio   VerificationSource = "portfolio"
	VerificationCertificate VerificationSource = "certificate"
	VerificationPeerReview  VerificationSource = "peer_review"
)

type InvitationStatus string

const (
	InvitationPending   InvitationStatus = "pending"
	InvitationAccepted  InvitationStatus = "accepted"
	InvitationRejected  InvitationStatus = "rejected"
	InvitationCancelled InvitationStatus = "cancelled"
)

type User struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Name         string         `gorm:"size:120;not null" json:"name"`
	Email        string         `gorm:"size:160;uniqueIndex;not null" json:"email"`
	PasswordHash string         `gorm:"size:255;not null" json:"-"`
	Role         UserRole       `gorm:"size:32;not null;default:student;index" json:"role"`
	AvatarURL    string         `gorm:"size:500" json:"avatar_url"`
	Bio          string         `gorm:"type:text" json:"bio"`
	University   string         `gorm:"size:160;index" json:"university"`
	Course       int            `gorm:"index" json:"course"`
	City         string         `gorm:"size:120" json:"city"`
	GitHubURL    string         `gorm:"column:github_url;size:500" json:"github_url"`
	PortfolioURL string         `gorm:"size:500" json:"portfolio_url"`
	Certificates []string       `gorm:"type:jsonb;serializer:json" json:"certificates"`
	HoursPerWeek int            `gorm:"default:10" json:"hours_per_week"`
	Rating       float64        `gorm:"type:decimal(5,2);default:0" json:"rating"`
	Reliability  float64        `gorm:"type:decimal(5,2);default:0" json:"reliability"`
	Skills       []Skill        `gorm:"many2many:user_skills;" json:"skills"`
	SkillDetails []UserSkill    `gorm:"foreignKey:UserID" json:"skill_details,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type Skill struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:80;uniqueIndex;not null" json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type UserSkill struct {
	ID        uint               `gorm:"primaryKey" json:"id"`
	UserID    uint               `gorm:"uniqueIndex:idx_user_skill;not null" json:"user_id"`
	SkillID   uint               `gorm:"uniqueIndex:idx_user_skill;not null" json:"skill_id"`
	Skill     Skill              `json:"skill"`
	Level     int                `gorm:"not null;default:1" json:"level"`
	Verified  bool               `gorm:"not null;default:false;index" json:"verified"`
	Source    VerificationSource `gorm:"size:32" json:"source"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
}

type Project struct {
	ID           uint            `gorm:"primaryKey" json:"id"`
	OwnerID      uint            `gorm:"index;not null" json:"owner_id"`
	Owner        User            `json:"owner"`
	Title        string          `gorm:"size:160;not null;index" json:"title"`
	Description  string          `gorm:"type:text;not null" json:"description"`
	Format       string          `gorm:"size:80;default:Online" json:"format"`
	Deadline     time.Time       `gorm:"index" json:"deadline"`
	Status       ProjectStatus   `gorm:"size:40;default:open;index" json:"status"`
	Capacity     int             `gorm:"default:5" json:"capacity"`
	FreeSlots    int             `gorm:"-" json:"free_slots"`
	IsSuitable   bool            `gorm:"-" json:"is_suitable"`
	Stack        []Skill         `gorm:"many2many:project_skills;" json:"stack"`
	Members      []ProjectMember `json:"members"`
	Applications []Application   `json:"applications,omitempty"`
	Roles        []ProjectRole   `json:"roles,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
	DeletedAt    gorm.DeletedAt  `gorm:"index" json:"-"`
}

type ProjectRole struct {
	ID             uint            `gorm:"primaryKey" json:"id"`
	ProjectID      uint            `gorm:"index;not null" json:"project_id"`
	Name           string          `gorm:"size:120;not null" json:"name"`
	HoursPerWeek   int             `gorm:"not null;default:5" json:"hours_per_week"`
	RequiredSkills []RequiredSkill `gorm:"foreignKey:ProjectRoleID" json:"required_skills"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

type RequiredSkill struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	ProjectRoleID uint      `gorm:"uniqueIndex:idx_role_skill;not null" json:"project_role_id"`
	SkillID       uint      `gorm:"uniqueIndex:idx_role_skill;not null" json:"skill_id"`
	Skill         Skill     `json:"skill"`
	MinLevel      int       `gorm:"not null;default:1" json:"min_level"`
	Weight        float64   `gorm:"not null;default:1" json:"weight"`
	CreatedAt     time.Time `json:"created_at"`
}

type ProjectMember struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	ProjectID     uint       `gorm:"uniqueIndex:idx_project_member;not null" json:"project_id"`
	UserID        uint       `gorm:"uniqueIndex:idx_project_member;not null" json:"user_id"`
	Role          MemberRole `gorm:"size:40;not null" json:"role"`
	ProjectRoleID *uint      `gorm:"index" json:"project_role_id,omitempty"`
	User          User       `json:"user"`
	Project       Project    `json:"project,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

type Application struct {
	ID        uint              `gorm:"primaryKey" json:"id"`
	ProjectID uint              `gorm:"uniqueIndex:idx_project_application;not null" json:"project_id"`
	UserID    uint              `gorm:"uniqueIndex:idx_project_application;not null" json:"user_id"`
	Status    ApplicationStatus `gorm:"size:40;default:pending;index" json:"status"`
	Message   string            `gorm:"type:text" json:"message"`
	Project   Project           `json:"project"`
	User      User              `json:"user"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

type Message struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ProjectID uint      `gorm:"index;not null" json:"project_id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	User      User      `json:"user"`
	Project   Project   `json:"project,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type Notification struct {
	ID         uint              `gorm:"primaryKey" json:"id"`
	UserID     uint              `gorm:"index;not null" json:"user_id"`
	Type       string            `gorm:"size:80;index;not null" json:"type"`
	Title      string            `gorm:"size:180;not null" json:"title"`
	Body       string            `gorm:"type:text;not null" json:"body"`
	Link       string            `gorm:"size:300" json:"link"`
	Read       bool              `gorm:"default:false;index" json:"read"`
	DedupeKey  string            `gorm:"size:180;uniqueIndex:idx_notification_dedupe,where:dedupe_key <> ''" json:"-"`
	ActionKind string            `gorm:"size:40" json:"action_kind,omitempty"`
	ActionID   uint              `json:"action_id,omitempty"`
	Logs       []NotificationLog `gorm:"foreignKey:NotificationID" json:"logs,omitempty"`
	CreatedAt  time.Time         `json:"created_at"`
}

type Invitation struct {
	ID            uint             `gorm:"primaryKey" json:"id"`
	ProjectID     uint             `gorm:"uniqueIndex:idx_project_invitee_role;not null" json:"project_id"`
	InviteeID     uint             `gorm:"uniqueIndex:idx_project_invitee_role;not null" json:"invitee_id"`
	ProjectRoleID uint             `gorm:"uniqueIndex:idx_project_invitee_role;not null" json:"project_role_id"`
	InviterID     uint             `gorm:"not null;index" json:"inviter_id"`
	Status        InvitationStatus `gorm:"size:20;not null;default:pending;index" json:"status"`
	Project       Project          `json:"project,omitempty"`
	Invitee       User             `gorm:"foreignKey:InviteeID" json:"invitee,omitempty"`
	ProjectRole   ProjectRole      `json:"project_role,omitempty"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
}

type PeerReview struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	ProjectID   uint      `gorm:"uniqueIndex:idx_peer_review;not null" json:"project_id"`
	ReviewerID  uint      `gorm:"uniqueIndex:idx_peer_review;not null" json:"reviewer_id"`
	RevieweeID  uint      `gorm:"uniqueIndex:idx_peer_review;not null" json:"reviewee_id"`
	Reliability int       `gorm:"not null" json:"reliability"`
	Skills      []string  `gorm:"type:jsonb;serializer:json" json:"skills"`
	Comment     string    `gorm:"type:text" json:"comment"`
	CreatedAt   time.Time `json:"created_at"`
}

type SkillVerification struct {
	ID         uint               `gorm:"primaryKey" json:"id"`
	UserID     uint               `gorm:"uniqueIndex:idx_skill_verification;not null" json:"user_id"`
	SkillID    uint               `gorm:"uniqueIndex:idx_skill_verification;not null" json:"skill_id"`
	Source     VerificationSource `gorm:"size:32;not null" json:"source"`
	Reference  string             `gorm:"size:500" json:"reference"`
	VerifiedBy uint               `gorm:"index" json:"verified_by"`
	CreatedAt  time.Time          `json:"created_at"`
}

type TelegramAccount struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	UserID          uint      `gorm:"uniqueIndex;not null" json:"user_id"`
	TelegramID      int64     `gorm:"uniqueIndex;not null" json:"-"`
	ChatID          int64     `gorm:"not null" json:"-"`
	NotificationsOn bool      `gorm:"not null;default:true" json:"notifications_on"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type TelegramLinkToken struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	UserID    uint       `gorm:"index;not null" json:"user_id"`
	TokenHash string     `gorm:"size:64;uniqueIndex;not null" json:"-"`
	ExpiresAt time.Time  `gorm:"index;not null" json:"expires_at"`
	UsedAt    *time.Time `json:"used_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type NotificationLog struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	NotificationID uint       `gorm:"index;not null" json:"notification_id"`
	UserID         uint       `gorm:"index;not null" json:"user_id"`
	Type           string     `gorm:"size:80;not null" json:"type"`
	Text           string     `gorm:"type:text;not null" json:"text"`
	ActionKind     string     `gorm:"size:40" json:"action_kind,omitempty"`
	ActionID       uint       `json:"action_id,omitempty"`
	Channel        string     `gorm:"size:20;not null" json:"channel"`
	Status         string     `gorm:"size:20;not null;index" json:"status"`
	Attempts       int        `gorm:"not null;default:0" json:"attempts"`
	Error          string     `gorm:"type:text" json:"error,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	DeliveredAt    *time.Time `json:"delivered_at,omitempty"`
}

type RefreshSession struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	UserID    uint       `gorm:"index;not null" json:"user_id"`
	TokenHash string     `gorm:"size:255;uniqueIndex;not null" json:"-"`
	ExpiresAt time.Time  `gorm:"index;not null" json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type Favorite struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"uniqueIndex:idx_favorite;not null" json:"user_id"`
	ProjectID uint      `gorm:"uniqueIndex:idx_favorite;not null" json:"project_id"`
	Project   Project   `json:"project"`
	CreatedAt time.Time `json:"created_at"`
}
