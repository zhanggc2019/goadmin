// Package model maps the persisted schema. Business DTOs live in domain.
package model

import (
	"time"

	"github.com/rs/xid"
	"gorm.io/gorm"
)

func assignID(id *string) error {
	if *id == "" {
		*id = xid.New().String()
	}
	return nil
}

type ActivityLog struct {
	ID         string    `gorm:"primaryKey;not null;size:255;index:activitylog_occurred_at_id,priority:2"`
	OccurredAt time.Time `gorm:"not null;index:activitylog_occurred_at_id,priority:1;index:activitylog_audit_occurred_at,priority:2;index:activitylog_actor_id_occurred_at,priority:2"`
	Day        string    `gorm:"not null;size:10;index:activitylog_day_audit_status,priority:1"`
	ActorID    string    `gorm:"not null;size:64;index:activitylog_actor_id_occurred_at,priority:1"`
	ActorName  string    `gorm:"not null;size:255"`
	Source     string    `gorm:"not null;size:12;default:'api'"`
	Method     string    `gorm:"not null;size:16"`
	Route      string    `gorm:"not null;size:255"`
	TargetID   string    `gorm:"not null;size:64"`
	IP         string    `gorm:"not null;size:45"`
	Status     int       `gorm:"not null;index:activitylog_day_audit_status,priority:3"`
	DurationMS int64     `gorm:"not null"`
	Audit      bool      `gorm:"not null;index:activitylog_audit_occurred_at,priority:1;index:activitylog_day_audit_status,priority:2"`
}

func (r *ActivityLog) BeforeCreate(*gorm.DB) error {
	return assignID(&r.ID)
}

type APIResource struct {
	ID        string    `gorm:"primaryKey;not null;size:300"`
	Method    string    `gorm:"not null;size:10;uniqueIndex:apiresource_method_path,priority:1"`
	Path      string    `gorm:"not null;size:255;uniqueIndex:apiresource_method_path,priority:2"`
	Handler   string    `gorm:"not null;size:255"`
	Module    string    `gorm:"size:50;index:apiresource_module,priority:1"`
	IsPublic  bool      `gorm:"not null;default:false;index:apiresource_is_public,priority:1"`
	CreatedAt time.Time `gorm:"not null;<-:create"`
	UpdatedAt time.Time `gorm:"not null"`
}

type AuthzState struct {
	ID         string    `gorm:"primaryKey;not null;size:16"`
	Generation int64     `gorm:"not null;default:0"`
	UpdatedAt  time.Time `gorm:"not null"`
}

type Department struct {
	ID        string      `gorm:"primaryKey;not null;size:255"`
	Name      string      `gorm:"not null;size:100;uniqueIndex:department_name_parent_id,priority:1"`
	Sequence  int         `gorm:"not null;default:0"`
	Leader    string      `gorm:"not null;size:64;default:''"`
	Phone     string      `gorm:"not null;size:20;default:''"`
	Email     string      `gorm:"not null;size:100;default:''"`
	Status    string      `gorm:"not null;size:32;check:chk_departments_status,status IN ('active', 'inactive');default:'active';index:department_status,priority:1"`
	CreatedAt time.Time   `gorm:"not null;<-:create"`
	UpdatedAt time.Time   `gorm:"not null"`
	ParentID  *string     `gorm:"size:255;uniqueIndex:department_name_parent_id,priority:2"`
	Parent    *Department `gorm:"foreignKey:ParentID;constraint:OnDelete:RESTRICT"`
}

func (r *Department) BeforeCreate(*gorm.DB) error {
	return assignID(&r.ID)
}

type DeviceAuthSession struct {
	ID              string `gorm:"primaryKey;not null;size:255"`
	DeviceCode      string `gorm:"not null;size:128;uniqueIndex:deviceauthsession_device_code,priority:1" json:"-"`
	UserCode        string `gorm:"not null;size:16;uniqueIndex:deviceauthsession_user_code,priority:1"`
	ClientID        string `gorm:"not null;size:64"`
	ClientName      string `gorm:"size:100"`
	Status          string `gorm:"not null;size:32;check:chk_device_auth_sessions_status,status IN ('pending', 'authorized', 'consumed', 'expired', 'denied');default:'pending';index:deviceauthsession_status,priority:1"`
	UserID          string `gorm:"size:255"`
	Interval        int    `gorm:"not null;default:5"`
	InvalidAttempts int    `gorm:"not null;default:0"`
	LastPolledAt    *time.Time
	ExpiresAt       time.Time `gorm:"not null;index:deviceauthsession_expires_at,priority:1"`
	AuthorizedAt    *time.Time
	ConsumedAt      *time.Time
	CreatedAt       time.Time `gorm:"not null;<-:create"`
	UpdatedAt       time.Time `gorm:"not null"`
}

func (r *DeviceAuthSession) BeforeCreate(*gorm.DB) error {
	return assignID(&r.ID)
}

type DictItem struct {
	ID        string    `gorm:"primaryKey;not null;size:20"`
	Label     string    `gorm:"not null;size:200;uniqueIndex:dictitem_type_id_label,priority:2"`
	Value     string    `gorm:"not null;size:200;uniqueIndex:dictitem_type_id_value,priority:2"`
	Sort      int       `gorm:"not null;default:0;index:dictitem_sort,priority:1"`
	IsDefault bool      `gorm:"not null;default:false;index:dictitem_type_id_is_default,priority:2"`
	Status    string    `gorm:"not null;size:32;check:chk_dict_items_status,status IN ('active', 'inactive');default:'active';index:dictitem_status,priority:1"`
	Color     string    `gorm:"size:50"`
	Remark    string    `gorm:"size:500"`
	CreatedAt time.Time `gorm:"not null;<-:create"`
	UpdatedAt time.Time `gorm:"not null"`
	TypeID    string    `gorm:"not null;size:20;uniqueIndex:dictitem_type_id_value,priority:1;uniqueIndex:dictitem_type_id_label,priority:1;index:dictitem_type_id,priority:1;index:dictitem_type_id_is_default,priority:1"`
	Type      *DictType `gorm:"foreignKey:TypeID;constraint:OnDelete:NO ACTION"`
}

func (r *DictItem) BeforeCreate(*gorm.DB) error {
	return assignID(&r.ID)
}

type DictType struct {
	ID        string    `gorm:"primaryKey;not null;size:20"`
	Code      string    `gorm:"not null;size:100;uniqueIndex:dicttype_code,priority:1"`
	Name      string    `gorm:"not null;size:200;index:dicttype_name,priority:1"`
	Status    string    `gorm:"not null;size:32;check:chk_dict_types_status,status IN ('active', 'inactive');default:'active';index:dicttype_status,priority:1"`
	Remark    string    `gorm:"size:500"`
	CreatedAt time.Time `gorm:"not null;<-:create"`
	UpdatedAt time.Time `gorm:"not null"`
}

func (r *DictType) BeforeCreate(*gorm.DB) error {
	return assignID(&r.ID)
}

type LoginLog struct {
	ID            string    `gorm:"primaryKey;not null;size:255"`
	Email         *string   `gorm:"size:100"`
	LoginIP       string    `gorm:"not null;size:45;index:loginlog_login_ip,priority:1"`
	UserAgent     string    `gorm:"not null;size:500"`
	Browser       string    `gorm:"size:100"`
	OS            string    `gorm:"size:100"`
	Device        string    `gorm:"size:100"`
	Status        string    `gorm:"not null;size:32;check:chk_login_logs_status,status IN ('success', 'failed');index:loginlog_status,priority:1"`
	Source        string    `gorm:"size:32;default:'local'"`
	FailureReason string    `gorm:"size:255"`
	LoginTime     time.Time `gorm:"not null;index:loginlog_login_time,priority:1;autoCreateTime"`
}

func (r *LoginLog) BeforeCreate(*gorm.DB) error {
	return assignID(&r.ID)
}

type Menu struct {
	ID           string         `gorm:"primaryKey;not null;size:32"`
	Name         string         `gorm:"not null;size:100"`
	Sequence     int            `gorm:"not null;default:0;index:menu_sequence,priority:1;index:menu_parent_id_sequence,priority:2"`
	Type         string         `gorm:"not null;size:20;default:'menu';index:menu_type,priority:1"`
	Path         string         `gorm:"size:100"`
	Icon         string         `gorm:"not null;size:100;default:''"`
	Component    string         `gorm:"size:100"`
	RouteName    string         `gorm:"size:50"`
	Query        string         `gorm:"size:200"`
	IsFrame      bool           `gorm:"not null;default:false;index:menu_is_frame,priority:1"`
	Visible      string         `gorm:"not null;size:10;default:'show';index:menu_visible,priority:1"`
	Permissions  string         `gorm:"size:100;index:menu_permissions,priority:1"`
	Status       string         `gorm:"not null;size:20;default:'active';index:menu_status,priority:1"`
	CreatedAt    time.Time      `gorm:"not null;<-:create"`
	UpdatedAt    time.Time      `gorm:"not null"`
	ParentID     *string        `gorm:"size:32;index:menu_parent_id,priority:1;index:menu_parent_id_sequence,priority:1"`
	Parent       *Menu          `gorm:"foreignKey:ParentID;constraint:OnDelete:SET NULL"`
	APIResources []*APIResource `gorm:"many2many:menu_api_resources;constraint:OnDelete:CASCADE"`
}

func (r *Menu) BeforeCreate(*gorm.DB) error {
	return assignID(&r.ID)
}

type Role struct {
	ID        string    `gorm:"primaryKey;not null;size:20"`
	Name      string    `gorm:"not null;size:100;uniqueIndex:role_name,priority:1"`
	Sequence  int       `gorm:"not null;default:0;index:role_sequence,priority:1"`
	IsSystem  bool      `gorm:"<-:create;not null;default:false"`
	Status    string    `gorm:"not null;size:20;default:'active';index:role_status,priority:1"`
	CreatedAt time.Time `gorm:"not null;<-:create"`
	UpdatedAt time.Time `gorm:"not null"`
	Menus     []*Menu   `gorm:"many2many:role_menus;constraint:OnDelete:CASCADE"`
}

func (r *Role) BeforeCreate(*gorm.DB) error {
	return assignID(&r.ID)
}

type User struct {
	ID           string  `gorm:"primaryKey;not null;size:255"`
	Username     string  `gorm:"not null;size:32;unique;index:user_username,priority:1"`
	Nickname     string  `gorm:"size:100"`
	Email        *string `gorm:"size:100;uniqueIndex:user_source_email,priority:2;index:user_email,priority:1"`
	Source       string  `gorm:"not null;size:32;check:chk_users_source,source IN ('shadmin', 'github', 'google');default:'shadmin';uniqueIndex:user_source_email,priority:1"`
	Phone        *string `gorm:"size:20;unique;index:user_phone,priority:1"`
	IsAdmin      bool    `gorm:"not null;default:false"`
	Status       string  `gorm:"not null;size:32;check:chk_users_status,status IN ('active', 'inactive', 'invited', 'suspended');default:'active';index:user_status,priority:1"`
	InvitedAt    *time.Time
	InvitedBy    string      `gorm:"size:255"`
	Avatar       string      `gorm:"size:255"`
	Password     *string     `gorm:"size:128" json:"-"`
	Bio          string      `gorm:"size:160"`
	CreatedAt    time.Time   `gorm:"not null;<-:create"`
	UpdatedAt    time.Time   `gorm:"not null"`
	DepartmentID *string     `gorm:"size:255"`
	Department   *Department `gorm:"foreignKey:DepartmentID;constraint:OnDelete:SET NULL"`
	Roles        []*Role     `gorm:"many2many:user_roles;constraint:OnDelete:CASCADE"`
}

func (r *User) BeforeCreate(*gorm.DB) error {
	return assignID(&r.ID)
}

type UserIdentity struct {
	ID              string    `gorm:"primaryKey;not null;size:255"`
	Provider        string    `gorm:"not null;size:32;uniqueIndex:useridentity_provider_provider_subject,priority:1"`
	ProviderSubject string    `gorm:"not null;size:255;uniqueIndex:useridentity_provider_provider_subject,priority:2"`
	CreatedAt       time.Time `gorm:"not null;<-:create"`
	UpdatedAt       time.Time `gorm:"not null"`
	UserID          string    `gorm:"not null;size:255;index:useridentity_user_id,priority:1"`
	User            *User     `gorm:"constraint:OnDelete:NO ACTION"`
}

func (r *UserIdentity) BeforeCreate(*gorm.DB) error {
	return assignID(&r.ID)
}

type UserInvitation struct {
	ID         string    `gorm:"primaryKey;not null;size:255"`
	TokenHash  string    `gorm:"not null;size:64;uniqueIndex:userinvitation_token_hash,priority:1" json:"-"`
	ExpiresAt  time.Time `gorm:"not null;index:userinvitation_expires_at,priority:1"`
	AcceptedAt *time.Time
	RevokedAt  *time.Time
	CreatedBy  string    `gorm:"not null;size:32"`
	CreatedAt  time.Time `gorm:"not null;<-:create"`
	UserID     string    `gorm:"not null;size:255;index:userinvitation_user_id,priority:1"`
	User       *User     `gorm:"constraint:OnDelete:NO ACTION"`
}

func (r *UserInvitation) BeforeCreate(*gorm.DB) error {
	return assignID(&r.ID)
}

type MenuAPIResource struct {
	MenuID        string `gorm:"primaryKey;not null;size:32"`
	APIResourceID string `gorm:"primaryKey;not null;size:300"`

	Menu        *Menu        `gorm:"constraint:OnDelete:CASCADE"`
	APIResource *APIResource `gorm:"constraint:OnDelete:CASCADE"`
}

type RoleMenu struct {
	RoleID string `gorm:"primaryKey;not null;size:20"`
	MenuID string `gorm:"primaryKey;not null;size:32"`

	Role *Role `gorm:"constraint:OnDelete:CASCADE"`
	Menu *Menu `gorm:"constraint:OnDelete:CASCADE"`
}

type UserRole struct {
	UserID string `gorm:"primaryKey;not null;size:255"`
	RoleID string `gorm:"primaryKey;not null;size:20"`

	User *User `gorm:"constraint:OnDelete:CASCADE"`
	Role *Role `gorm:"constraint:OnDelete:CASCADE"`
}
