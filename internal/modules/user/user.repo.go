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
	if r.db == nil || !r.db.Enabled() || r.db.Native() == nil {
		return nil, appErrors.ErrDatabaseDisabled
	}
	return r.db.Native(), nil
}

// conn 优先复用 ctx 中的事务，没有事务时使用连接池。
func (r *Repository) conn(ctx context.Context) (*gorm.DB, error) {
	db, err := r.nativeDB()
	if err != nil {
		return nil, err
	}
	return pkgdb.FromContext(ctx, db), nil
}

// WithTx 在事务中执行 fn，仓储方法通过 ctx 自动复用该事务。
func (r *Repository) WithTx(ctx context.Context, fn func(context.Context) error) error {
	db, err := r.nativeDB()
	if err != nil {
		return err
	}

	return pkgdb.WithTx(ctx, db, fn)
}

// GetUserByID 查询用户，不存在时返回 ErrNotFound。
func (r *Repository) GetUserByID(ctx context.Context, id uint) (*User, error) {
	db, err := r.conn(ctx)
	if err != nil {
		return nil, err
	}

	var user User
	if err := db.First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, appErrors.ErrNotFound
		}
		return nil, fmt.Errorf("get user by id failed: %w", err)
	}

	return &user, nil
}

func (r *Repository) ListUsers(ctx context.Context, query GetUserListQuery) ([]User, int64, error) {
	db, err := r.conn(ctx)
	if err != nil {
		return nil, 0, err
	}

	base := db.Model(&User{})
	if query.Status > 0 {
		base = base.Where("status = ?", query.Status)
	}

	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		like := likePattern(keyword)
		base = base.Where(
			"username LIKE ? ESCAPE '\\' OR nickname LIKE ? ESCAPE '\\' OR mobile LIKE ? ESCAPE '\\' OR email LIKE ? ESCAPE '\\'",
			like, like, like, like,
		)
	}

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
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
	db, err := r.conn(ctx)
	if err != nil {
		return nil, err
	}

	var user User
	if err := db.Where("username = ?", username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("get user by username failed: %w", err)
	}

	return &user, nil
}

func (r *Repository) HasAuthKey(ctx context.Context, authType int8, authKey string, excludeUserID uint) (bool, error) {
	db, err := r.conn(ctx)
	if err != nil {
		return false, err
	}

	query := db.Model(&UserAuth{}).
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
	db, err := r.conn(ctx)
	if err != nil {
		return nil, err
	}

	var auth UserAuth
	if err := db.
		Where("user_id = ? AND auth_type = ?", userID, authType).
		First(&auth).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("get user auth failed: %w", err)
	}

	return &auth, nil
}

func (r *Repository) CreateUser(ctx context.Context, user *User, auths []UserAuth) error {
	db, err := r.conn(ctx)
	if err != nil {
		return err
	}

	if err := db.Create(user).Error; err != nil {
		return fmt.Errorf("create user failed: %w", err)
	}

	for i := range auths {
		auths[i].UserID = user.ID
	}
	if len(auths) > 0 {
		if err := db.Create(&auths).Error; err != nil {
			return fmt.Errorf("create user auths failed: %w", err)
		}
	}

	return nil
}

func (r *Repository) UpdateUserFields(ctx context.Context, userID uint, updates map[string]any) error {
	if len(updates) == 0 {
		return nil
	}

	db, err := r.conn(ctx)
	if err != nil {
		return err
	}

	if err := db.Model(&User{}).Where("id = ?", userID).Updates(updates).Error; err != nil {
		return fmt.Errorf("update user fields failed: %w", err)
	}

	return nil
}

func (r *Repository) UpsertUserAuth(ctx context.Context, auth *UserAuth) error {
	db, err := r.conn(ctx)
	if err != nil {
		return err
	}

	var existing UserAuth
	err = db.
		Where("user_id = ? AND auth_type = ?", auth.UserID, auth.AuthType).
		First(&existing).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("find user auth failed: %w", err)
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err := db.Create(auth).Error; err != nil {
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
	if err := db.Model(&UserAuth{}).Where("id = ?", existing.ID).Updates(updates).Error; err != nil {
		return fmt.Errorf("update user auth failed: %w", err)
	}

	return nil
}

func (r *Repository) DeleteUserAuthByType(ctx context.Context, userID uint, authType int8) error {
	db, err := r.conn(ctx)
	if err != nil {
		return err
	}

	if err := db.
		Where("user_id = ? AND auth_type = ?", userID, authType).
		Delete(&UserAuth{}).Error; err != nil {
		return fmt.Errorf("delete user auth failed: %w", err)
	}

	return nil
}

func (r *Repository) UpdateUserAuthsStatus(ctx context.Context, userID uint, status int8) error {
	db, err := r.conn(ctx)
	if err != nil {
		return err
	}

	if err := db.
		Model(&UserAuth{}).
		Where("user_id = ?", userID).
		Update("status", status).Error; err != nil {
		return fmt.Errorf("update user auth status failed: %w", err)
	}

	return nil
}

func (r *Repository) UpdateUserAuthsPassword(ctx context.Context, userID uint, passwordHash, passwordSalt string) error {
	db, err := r.conn(ctx)
	if err != nil {
		return err
	}

	if err := db.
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

func (r *Repository) SoftDeleteUser(ctx context.Context, userID uint) error {
	db, err := r.conn(ctx)
	if err != nil {
		return err
	}

	if err := db.Delete(&User{}, userID).Error; err != nil {
		return fmt.Errorf("soft delete user failed: %w", err)
	}
	return nil
}

func (r *Repository) SoftDeleteUserAuths(ctx context.Context, userID uint) error {
	db, err := r.conn(ctx)
	if err != nil {
		return err
	}

	if err := db.Where("user_id = ?", userID).Delete(&UserAuth{}).Error; err != nil {
		return fmt.Errorf("soft delete user auths failed: %w", err)
	}
	return nil
}

func likePattern(keyword string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + replacer.Replace(keyword) + "%"
}
