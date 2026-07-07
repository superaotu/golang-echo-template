package user

import "time"

type GetUserListQuery struct {
	Page     int
	PageSize int
	Keyword  string
	Status   int8
}

type CreateUserRequest struct {
	Username  string `json:"username"`
	Nickname  string `json:"nickname"`
	RealName  string `json:"realName"`
	AvatarURL string `json:"avatarUrl"`
	Mobile    string `json:"mobile"`
	Email     string `json:"email"`
	Gender    int8   `json:"gender"`
	Birthday  string `json:"birthday"`
	Bio       string `json:"bio"`
	Remark    string `json:"remark"`
	Password  string `json:"password"`
}

type UpdateUserInfoRequest struct {
	ID        uint   `json:"id"`
	Nickname  string `json:"nickname"`
	RealName  string `json:"realName"`
	AvatarURL string `json:"avatarUrl"`
	Mobile    string `json:"mobile"`
	Email     string `json:"email"`
	Gender    int8   `json:"gender"`
	Birthday  string `json:"birthday"`
	Bio       string `json:"bio"`
	Remark    string `json:"remark"`
}

type UpdateUserStatusRequest struct {
	ID     uint `json:"id"`
	Status int8 `json:"status"`
}

type ResetUserPasswordRequest struct {
	ID       uint   `json:"id"`
	Password string `json:"password"`
}

type DeleteUserRequest struct {
	ID uint `json:"id"`
}

type UserInfoResponse struct {
	ID          uint       `json:"id"`
	UserNo      string     `json:"userNo"`
	Username    string     `json:"username"`
	Nickname    string     `json:"nickname"`
	RealName    string     `json:"realName"`
	AvatarURL   string     `json:"avatarUrl"`
	Mobile      string     `json:"mobile"`
	Email       string     `json:"email"`
	Gender      int8       `json:"gender"`
	Birthday    string     `json:"birthday"`
	Bio         string     `json:"bio"`
	Status      int8       `json:"status"`
	LastLoginAt *time.Time `json:"lastLoginAt"`
	Remark      string     `json:"remark"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

type UserListResponse struct {
	Items    []UserInfoResponse `json:"items"`
	Total    int64              `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"pageSize"`
}

type CreateUserResponse struct {
	ID uint `json:"id"`
}
