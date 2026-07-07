package user

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"

	appErrors "echo-template/pkg/errors"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Service 是用户模块业务层。
type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetUserInfo(ctx context.Context, id uint) (*UserInfoResponse, error) {
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, appErrors.ErrNotFound
	}

	resp := toUserInfoResponse(*user)
	return &resp, nil
}

func (s *Service) GetUserList(ctx context.Context, query GetUserListQuery) (*UserListResponse, error) {
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}
	if query.PageSize > 100 {
		query.PageSize = 100
	}

	users, total, err := s.repo.ListUsers(ctx, query)
	if err != nil {
		return nil, err
	}

	items := make([]UserInfoResponse, 0, len(users))
	for _, user := range users {
		items = append(items, toUserInfoResponse(user))
	}

	return &UserListResponse{
		Items:    items,
		Total:    total,
		Page:     query.Page,
		PageSize: query.PageSize,
	}, nil
}

func (s *Service) CreateUser(ctx context.Context, req CreateUserRequest) (*CreateUserResponse, error) {
	if err := validateCreateUserRequest(req); err != nil {
		return nil, err
	}

	username := strings.TrimSpace(req.Username)
	existingUser, err := s.repo.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, appErrors.NewAPIError(http.StatusConflict, 40001, "username already exists")
	}

	if err := s.ensureOptionalAuthUnique(ctx, AuthTypeMobile, req.Mobile, 0, "mobile already exists"); err != nil {
		return nil, err
	}
	if err := s.ensureOptionalAuthUnique(ctx, AuthTypeEmail, req.Email, 0, "email already exists"); err != nil {
		return nil, err
	}

	birthday, err := parseBirthday(req.Birthday)
	if err != nil {
		return nil, err
	}

	passwordSalt, passwordHash, err := hashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &User{
		UserNo:    generateUserNo(),
		Username:  username,
		Nickname:  strings.TrimSpace(req.Nickname),
		RealName:  strings.TrimSpace(req.RealName),
		AvatarURL: strings.TrimSpace(req.AvatarURL),
		Mobile:    strings.TrimSpace(req.Mobile),
		Email:     strings.TrimSpace(req.Email),
		Gender:    req.Gender,
		Birthday:  birthday,
		Bio:       strings.TrimSpace(req.Bio),
		Status:    UserStatusActive,
		Remark:    strings.TrimSpace(req.Remark),
	}
	if user.Nickname == "" {
		user.Nickname = username
	}

	auths := []UserAuth{
		{
			AuthType:     AuthTypeUsername,
			AuthKey:      username,
			PasswordHash: passwordHash,
			PasswordSalt: passwordSalt,
			IsPrimary:    true,
			Status:       UserStatusActive,
		},
	}
	if mobile := strings.TrimSpace(req.Mobile); mobile != "" {
		auths = append(auths, UserAuth{
			AuthType:     AuthTypeMobile,
			AuthKey:      mobile,
			PasswordHash: passwordHash,
			PasswordSalt: passwordSalt,
			IsPrimary:    false,
			Status:       UserStatusActive,
		})
	}
	if email := strings.TrimSpace(req.Email); email != "" {
		auths = append(auths, UserAuth{
			AuthType:     AuthTypeEmail,
			AuthKey:      email,
			PasswordHash: passwordHash,
			PasswordSalt: passwordSalt,
			IsPrimary:    false,
			Status:       UserStatusActive,
		})
	}

	if err := s.repo.WithTx(ctx, func(tx *gorm.DB) error {
		return s.repo.CreateUserTx(ctx, tx, user, auths)
	}); err != nil {
		return nil, err
	}

	return &CreateUserResponse{ID: user.ID}, nil
}

func (s *Service) UpdateUserInfo(ctx context.Context, req UpdateUserInfoRequest) error {
	if req.ID == 0 {
		return appErrors.NewAPIError(http.StatusBadRequest, 40000, "id is required")
	}
	if req.Gender < 0 || req.Gender > 2 {
		return appErrors.NewAPIError(http.StatusBadRequest, 40000, "gender is invalid")
	}

	user, err := s.repo.GetUserByID(ctx, req.ID)
	if err != nil {
		return err
	}
	if user == nil {
		return appErrors.ErrNotFound
	}

	if err := s.ensureOptionalAuthUnique(ctx, AuthTypeMobile, req.Mobile, req.ID, "mobile already exists"); err != nil {
		return err
	}
	if err := s.ensureOptionalAuthUnique(ctx, AuthTypeEmail, req.Email, req.ID, "email already exists"); err != nil {
		return err
	}

	birthday, err := parseBirthday(req.Birthday)
	if err != nil {
		return err
	}

	usernameAuth, err := s.repo.GetUserAuthByUserAndType(ctx, req.ID, AuthTypeUsername)
	if err != nil {
		return err
	}
	if usernameAuth == nil {
		return appErrors.ErrInternalServerError
	}

	updates := map[string]any{
		"nickname":   strings.TrimSpace(req.Nickname),
		"real_name":  strings.TrimSpace(req.RealName),
		"avatar_url": strings.TrimSpace(req.AvatarURL),
		"mobile":     strings.TrimSpace(req.Mobile),
		"email":      strings.TrimSpace(req.Email),
		"gender":     req.Gender,
		"birthday":   birthday,
		"bio":        strings.TrimSpace(req.Bio),
		"remark":     strings.TrimSpace(req.Remark),
	}

	return s.repo.WithTx(ctx, func(tx *gorm.DB) error {
		if err := s.repo.UpdateUserFieldsTx(ctx, tx, req.ID, updates); err != nil {
			return err
		}

		if err := s.syncOptionalAuthTx(ctx, tx, req.ID, AuthTypeMobile, strings.TrimSpace(req.Mobile), usernameAuth); err != nil {
			return err
		}
		if err := s.syncOptionalAuthTx(ctx, tx, req.ID, AuthTypeEmail, strings.TrimSpace(req.Email), usernameAuth); err != nil {
			return err
		}

		return nil
	})
}

func (s *Service) UpdateUserStatus(ctx context.Context, req UpdateUserStatusRequest) error {
	if req.ID == 0 {
		return appErrors.NewAPIError(http.StatusBadRequest, 40000, "id is required")
	}
	if req.Status != UserStatusActive && req.Status != UserStatusDisabled && req.Status != UserStatusDeleted {
		return appErrors.NewAPIError(http.StatusBadRequest, 40000, "status is invalid")
	}

	user, err := s.repo.GetUserByID(ctx, req.ID)
	if err != nil {
		return err
	}
	if user == nil {
		return appErrors.ErrNotFound
	}

	authStatus := UserStatusActive
	if req.Status != UserStatusActive {
		authStatus = UserStatusDisabled
	}

	return s.repo.WithTx(ctx, func(tx *gorm.DB) error {
		if err := s.repo.UpdateUserFieldsTx(ctx, tx, req.ID, map[string]any{"status": req.Status}); err != nil {
			return err
		}
		return s.repo.UpdateUserAuthsStatusTx(ctx, tx, req.ID, authStatus)
	})
}

func (s *Service) ResetUserPassword(ctx context.Context, req ResetUserPasswordRequest) error {
	if req.ID == 0 {
		return appErrors.NewAPIError(http.StatusBadRequest, 40000, "id is required")
	}
	if len(strings.TrimSpace(req.Password)) < 6 {
		return appErrors.NewAPIError(http.StatusBadRequest, 40003, "password must be at least 6 characters")
	}

	user, err := s.repo.GetUserByID(ctx, req.ID)
	if err != nil {
		return err
	}
	if user == nil {
		return appErrors.ErrNotFound
	}

	passwordSalt, passwordHash, err := hashPassword(req.Password)
	if err != nil {
		return err
	}

	return s.repo.WithTx(ctx, func(tx *gorm.DB) error {
		return s.repo.UpdateUserAuthsPasswordTx(ctx, tx, req.ID, passwordHash, passwordSalt)
	})
}

func (s *Service) DeleteUser(ctx context.Context, req DeleteUserRequest) error {
	if req.ID == 0 {
		return appErrors.NewAPIError(http.StatusBadRequest, 40000, "id is required")
	}

	user, err := s.repo.GetUserByID(ctx, req.ID)
	if err != nil {
		return err
	}
	if user == nil {
		return appErrors.ErrNotFound
	}

	return s.repo.WithTx(ctx, func(tx *gorm.DB) error {
		if err := s.repo.UpdateUserFieldsTx(ctx, tx, req.ID, map[string]any{"status": UserStatusDeleted}); err != nil {
			return err
		}
		if err := s.repo.UpdateUserAuthsStatusTx(ctx, tx, req.ID, UserStatusDisabled); err != nil {
			return err
		}
		if err := s.repo.SoftDeleteUserTx(ctx, tx, req.ID); err != nil {
			return err
		}
		return s.repo.SoftDeleteUserAuthsTx(ctx, tx, req.ID)
	})
}

func validateCreateUserRequest(req CreateUserRequest) error {
	if strings.TrimSpace(req.Username) == "" {
		return appErrors.NewAPIError(http.StatusBadRequest, 40000, "username is required")
	}
	if len(strings.TrimSpace(req.Password)) < 6 {
		return appErrors.NewAPIError(http.StatusBadRequest, 40003, "password must be at least 6 characters")
	}
	if req.Gender < 0 || req.Gender > 2 {
		return appErrors.NewAPIError(http.StatusBadRequest, 40000, "gender is invalid")
	}
	return nil
}

func (s *Service) ensureOptionalAuthUnique(ctx context.Context, authType int8, authKey string, excludeUserID uint, message string) error {
	authKey = strings.TrimSpace(authKey)
	if authKey == "" {
		return nil
	}

	exists, err := s.repo.HasAuthKey(ctx, authType, authKey, excludeUserID)
	if err != nil {
		return err
	}
	if exists {
		return appErrors.NewAPIError(http.StatusConflict, 40900, message)
	}

	return nil
}

func (s *Service) syncOptionalAuthTx(ctx context.Context, tx *gorm.DB, userID uint, authType int8, authKey string, sourceAuth *UserAuth) error {
	if authKey == "" {
		return s.repo.DeleteUserAuthByTypeTx(ctx, tx, userID, authType)
	}

	auth := &UserAuth{
		UserID:       userID,
		AuthType:     authType,
		AuthKey:      authKey,
		PasswordHash: sourceAuth.PasswordHash,
		PasswordSalt: sourceAuth.PasswordSalt,
		IsPrimary:    false,
		Status:       sourceAuth.Status,
	}
	return s.repo.UpsertUserAuthTx(ctx, tx, auth)
}

func parseBirthday(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}

	birthday, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil, appErrors.NewAPIError(http.StatusBadRequest, 40000, "birthday must be formatted as YYYY-MM-DD")
	}

	return &birthday, nil
}

func hashPassword(password string) (string, string, error) {
	salt := make([]byte, 8)
	if _, err := rand.Read(salt); err != nil {
		return "", "", fmt.Errorf("generate password salt failed: %w", err)
	}

	passwordSalt := hex.EncodeToString(salt)
	hash, err := bcrypt.GenerateFromPassword([]byte(password+passwordSalt), bcrypt.DefaultCost)
	if err != nil {
		return "", "", fmt.Errorf("generate password hash failed: %w", err)
	}

	return passwordSalt, string(hash), nil
}

func generateUserNo() string {
	random := make([]byte, 4)
	if _, err := rand.Read(random); err != nil {
		return time.Now().Format("20060102150405")
	}
	return fmt.Sprintf("U%s%s", time.Now().Format("20060102150405"), strings.ToUpper(hex.EncodeToString(random)))
}

func toUserInfoResponse(user User) UserInfoResponse {
	birthday := ""
	if user.Birthday != nil {
		birthday = user.Birthday.Format("2006-01-02")
	}

	return UserInfoResponse{
		ID:          user.ID,
		UserNo:      user.UserNo,
		Username:    user.Username,
		Nickname:    user.Nickname,
		RealName:    user.RealName,
		AvatarURL:   user.AvatarURL,
		Mobile:      user.Mobile,
		Email:       user.Email,
		Gender:      user.Gender,
		Birthday:    birthday,
		Bio:         user.Bio,
		Status:      user.Status,
		LastLoginAt: user.LastLoginAt,
		Remark:      user.Remark,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}
}
