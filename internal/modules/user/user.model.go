package user

import (
	"time"

	"echo-template/pkg/gorm/model"
)

const (
	UserStatusActive   int8 = 1
	UserStatusDisabled int8 = 2
	UserStatusDeleted  int8 = 3
)

const (
	AuthTypeUsername int8 = 1
	AuthTypeMobile   int8 = 2
	AuthTypeEmail    int8 = 3
)

// User 是用户主体信息表。
type User struct {
	model.BaseModel

	UserNo      string     `gorm:"column:user_no;size:32;not null;uniqueIndex" json:"userNo"`
	Username    string     `gorm:"size:64;not null;uniqueIndex" json:"username"`
	Nickname    string     `gorm:"size:64;not null;default:''" json:"nickname"`
	RealName    string     `gorm:"column:real_name;size:64;not null;default:''" json:"realName"`
	AvatarURL   string     `gorm:"column:avatar_url;size:255;not null;default:''" json:"avatarUrl"`
	Mobile      string     `gorm:"size:20;not null;default:'';index" json:"mobile"`
	Email       string     `gorm:"size:128;not null;default:'';index" json:"email"`
	Gender      int8       `gorm:"not null;default:0" json:"gender"`
	Birthday    *time.Time `json:"birthday"`
	Bio         string     `gorm:"size:255;not null;default:''" json:"bio"`
	Status      int8       `gorm:"not null;default:1;index" json:"status"`
	LastLoginAt *time.Time `gorm:"column:last_login_at" json:"lastLoginAt"`
	Remark      string     `gorm:"size:255;not null;default:''" json:"remark"`
}

func (User) TableName() string {
	return "users"
}

// UserAuth 是用户登录认证信息。
type UserAuth struct {
	model.BaseModel

	UserID       uint       `gorm:"column:user_id;not null;index" json:"userId"`
	AuthType     int8       `gorm:"column:auth_type;not null;uniqueIndex:uk_user_auths_type_key" json:"authType"`
	AuthKey      string     `gorm:"column:auth_key;size:128;not null;default:'';uniqueIndex:uk_user_auths_type_key" json:"authKey"`
	PasswordHash string     `gorm:"column:password_hash;size:255;not null;default:''" json:"-"`
	PasswordSalt string     `gorm:"column:password_salt;size:64;not null;default:''" json:"-"`
	IsPrimary    bool       `gorm:"column:is_primary;not null;default:false" json:"isPrimary"`
	Status       int8       `gorm:"not null;default:1;index" json:"status"`
	LastLoginAt  *time.Time `gorm:"column:last_login_at" json:"lastLoginAt"`
}

func (UserAuth) TableName() string {
	return "user_auths"
}
