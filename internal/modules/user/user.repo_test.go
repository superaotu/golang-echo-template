package user

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	appErrors "echo-template/pkg/errors"
	pkgdb "echo-template/pkg/gorm"
)

func TestRepositoryListUsers_PaginationAndLike(t *testing.T) {
	ctx := context.Background()
	repo := newSQLiteRepository(t)

	names := []string{"ada", "100%", "bob"}
	var bobID uint
	for i, name := range names {
		user := &User{
			UserNo:   "U" + name,
			Username: name,
			Nickname: name,
			Status:   UserStatusActive,
		}
		if err := repo.CreateUser(ctx, user, nil); err != nil {
			t.Fatal(err)
		}
		if name == "bob" {
			bobID = user.ID
		}
		if i == 0 && user.ID == 0 {
			t.Fatal("expected sqlite to assign an id")
		}
	}
	if err := repo.SoftDeleteUser(ctx, bobID); err != nil {
		t.Fatal(err)
	}

	users, total, err := repo.ListUsers(ctx, GetUserListQuery{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(users) != 2 {
		t.Fatalf("expected 2 active users, total=%d len=%d", total, len(users))
	}

	users, total, err = repo.ListUsers(ctx, GetUserListQuery{Page: 1, PageSize: 1})
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(users) != 1 {
		t.Fatalf("expected page size to stay independent of count, total=%d len=%d", total, len(users))
	}

	users, total, err = repo.ListUsers(ctx, GetUserListQuery{Page: 1, PageSize: 10, Keyword: "100%"})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(users) != 1 || users[0].Username != "100%" {
		t.Fatalf("expected literal percent match, total=%d users=%v", total, users)
	}
}

func TestRepositoryWithTx_Rollback(t *testing.T) {
	ctx := context.Background()
	repo := newSQLiteRepository(t)
	errRollback := errors.New("rollback")

	err := repo.WithTx(ctx, func(ctx context.Context) error {
		if err := repo.CreateUser(ctx, &User{UserNo: "Utx", Username: "tx", Status: UserStatusActive}, nil); err != nil {
			return err
		}
		// 事务内应能读到未提交的数据，说明 ctx 中的事务被复用。
		if _, err := repo.GetUserByUsername(ctx, "tx"); err != nil {
			return err
		}
		return errRollback
	})
	if !errors.Is(err, errRollback) {
		t.Fatalf("expected rollback error, got %v", err)
	}

	user, err := repo.GetUserByUsername(ctx, "tx")
	if err != nil {
		t.Fatal(err)
	}
	if user != nil {
		t.Fatal("expected transaction to be rolled back")
	}
}

func TestRepositoryListUsers_DatabaseDisabled(t *testing.T) {
	db, err := pkgdb.NewClient(pkgdb.Config{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = NewRepository(db).ListUsers(context.Background(), GetUserListQuery{Page: 1, PageSize: 10})
	if !errors.Is(err, appErrors.ErrDatabaseDisabled) {
		t.Fatalf("expected database disabled, got %v", err)
	}
}

func newSQLiteRepository(t *testing.T) *Repository {
	t.Helper()
	cfg := pkgdb.Config{Enabled: true, Driver: "sqlite", DSN: filepath.Join(t.TempDir(), "users.db")}
	dialector, err := pkgdb.NewDialector(cfg)
	if err != nil {
		t.Fatal(err)
	}
	db, err := pkgdb.NewClient(cfg, dialector)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Native().AutoMigrate(&User{}, &UserAuth{}); err != nil {
		t.Fatal(err)
	}
	return NewRepository(db)
}
