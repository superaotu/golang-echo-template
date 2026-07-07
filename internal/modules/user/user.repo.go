package user

import (
	"context"
	"errors"
	"fmt"
	"strings"

	appErrors "echo-template/pkg/errors"
	pkgdb "echo-template/pkg/gorm"

	"gorm.io/gorm"
)

// Repository 负责用户模块的数据访问。
type Repository struct {
	db pkgdb.Client
}

func NewRepository(db pkgdb.Client) *Repository {
	return &Repository{db: db}
}

func (r *Repository) nativeDB() (*gorm.DB, error) {
	if r.db.Native() == nil {
		return nil, appErrors.ErrInternalServerError
	}
	return r.db.Native(), nil
}

func (r *Repository) WithTx(ctx context.Context, fn func(tx *gorm.DB) error) error {
	db, err := r.nativeDB()
	if err != nil {
		return err
	}

	return db.WithContext(ctx).Transaction(fn)
}

func (r *Repository) GetUserByID(ctx context.Context, id uint) (*User, error) {
	db, err := r.nativeDB()
	if err != nil {
		return nil, err
	}

	var user User
	if err := db.WithContext(ctx).First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("get user by id failed: %w", err)
	}

	return &user, nil
}

func (r *Repository) ListUsers(ctx context.Context, query GetUserListQuery) ([]User, int64, error) {
	db, err := r.nativeDB()
	if err != nil {
		return nil, 0, err
	}

	base := db.WithContext(ctx).Model(&User{})
	if query.Status > 0 {
		base = base.Where("status = ?", query.Status)
	}

	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		like := "%" + keyword + "%"
		base = base.Where(
			"username LIKE ? OR nickname LIKE ? OR mobile LIKE ? OR email LIKE ?",
			like, like, like, like,
		)
	}

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count users failed: %w", err)
	}

	var users []User
	if err := base.
		Order("id DESC").
		Offset((query.Page - 1) * query.PageSize).
		Limit(query.PageSize).
		Find(&users).Error; err != nil {
		return nil, 0, fmt.Errorf("list users failed: %w", err)
	}

	return users, total, nil
}

func (r *Repository) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	db, err := r.nativeDB()
	if err != nil {
		return nil, err
	}

	var user User
	if err := db.WithContext(ctx).Where("username = ?", username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("get user by username failed: %w", err)
	}

	return &user, nil
}

func (r *Repository) HasAuthKey(ctx context.Context, authType int8, authKey string, excludeUserID uint) (bool, error) {
	db, err := r.nativeDB()
	if err != nil {
		return false, err
	}

	query := db.WithContext(ctx).Model(&UserAuth{}).
		Where("auth_type = ? AND auth_key = ?", authType, authKey)
	if excludeUserID > 0 {
		query = query.Where("user_id <> ?", excludeUserID)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return false, fmt.Errorf("check auth key failed: %w", err)
	}

	return count > 0, nil
}

func (r *Repository) GetUserAuthByUserAndType(ctx context.Context, userID uint, authType int8) (*UserAuth, error) {
	db, err := r.nativeDB()
	if err != nil {
		return nil, err
	}

	var auth UserAuth
	if err := db.WithContext(ctx).
		Where("user_id = ? AND auth_type = ?", userID, authType).
		First(&auth).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("get user auth failed: %w", err)
	}

	return &auth, nil
}

func (r *Repository) CreateUserTx(ctx context.Context, tx *gorm.DB, user *User, auths []UserAuth) error {
	if err := tx.WithContext(ctx).Create(user).Error; err != nil {
		return fmt.Errorf("create user failed: %w", err)
	}

	for i := range auths {
		auths[i].UserID = user.ID
	}
	if len(auths) > 0 {
		if err := tx.WithContext(ctx).Create(&auths).Error; err != nil {
			return fmt.Errorf("create user auths failed: %w", err)
		}
	}

	return nil
}

func (r *Repository) UpdateUserFieldsTx(ctx context.Context, tx *gorm.DB, userID uint, updates map[string]any) error {
	if len(updates) == 0 {
		return nil
	}

	if err := tx.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Updates(updates).Error; err != nil {
		return fmt.Errorf("update user fields failed: %w", err)
	}

	return nil
}

func (r *Repository) UpsertUserAuthTx(ctx context.Context, tx *gorm.DB, auth *UserAuth) error {
	var existing UserAuth
	err := tx.WithContext(ctx).
		Where("user_id = ? AND auth_type = ?", auth.UserID, auth.AuthType).
		First(&existing).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("find user auth failed: %w", err)
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err := tx.WithContext(ctx).Create(auth).Error; err != nil {
			return fmt.Errorf("create user auth failed: %w", err)
		}
		return nil
	}

	updates := map[string]any{
		"auth_key":      auth.AuthKey,
		"password_hash": auth.PasswordHash,
		"password_salt": auth.PasswordSalt,
		"is_primary":    auth.IsPrimary,
		"status":        auth.Status,
		"last_login_at": auth.LastLoginAt,
	}
	if err := tx.WithContext(ctx).Model(&UserAuth{}).Where("id = ?", existing.ID).Updates(updates).Error; err != nil {
		return fmt.Errorf("update user auth failed: %w", err)
	}

	return nil
}

func (r *Repository) DeleteUserAuthByTypeTx(ctx context.Context, tx *gorm.DB, userID uint, authType int8) error {
	if err := tx.WithContext(ctx).
		Where("user_id = ? AND auth_type = ?", userID, authType).
		Delete(&UserAuth{}).Error; err != nil {
		return fmt.Errorf("delete user auth failed: %w", err)
	}

	return nil
}

func (r *Repository) UpdateUserAuthsStatusTx(ctx context.Context, tx *gorm.DB, userID uint, status int8) error {
	if err := tx.WithContext(ctx).
		Model(&UserAuth{}).
		Where("user_id = ?", userID).
		Update("status", status).Error; err != nil {
		return fmt.Errorf("update user auth status failed: %w", err)
	}

	return nil
}

func (r *Repository) UpdateUserAuthsPasswordTx(ctx context.Context, tx *gorm.DB, userID uint, passwordHash, passwordSalt string) error {
	if err := tx.WithContext(ctx).
		Model(&UserAuth{}).
		Where("user_id = ?", userID).
		Updates(map[string]any{
			"password_hash": passwordHash,
			"password_salt": passwordSalt,
		}).Error; err != nil {
		return fmt.Errorf("update user auth password failed: %w", err)
	}

	return nil
}

func (r *Repository) SoftDeleteUserTx(ctx context.Context, tx *gorm.DB, userID uint) error {
	if err := tx.WithContext(ctx).Delete(&User{}, userID).Error; err != nil {
		return fmt.Errorf("soft delete user failed: %w", err)
	}
	return nil
}

func (r *Repository) SoftDeleteUserAuthsTx(ctx context.Context, tx *gorm.DB, userID uint) error {
	if err := tx.WithContext(ctx).Where("user_id = ?", userID).Delete(&UserAuth{}).Error; err != nil {
		return fmt.Errorf("soft delete user auths failed: %w", err)
	}
	return nil
}
