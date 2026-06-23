package service

import (
	"context"
	"testing"
	"time"

	"github.com/employment-center/campus-recruitment/config"
	"github.com/employment-center/campus-recruitment/internal/dto/request"
	"github.com/employment-center/campus-recruitment/internal/model"
	"github.com/employment-center/campus-recruitment/pkg/apperrors"
	"github.com/employment-center/campus-recruitment/pkg/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// fakeUserRepo 实现 repository.UserRepository 用于测试
type fakeUserRepo struct {
	users map[string]*model.User // key = username
	byID  map[uint64]*model.User
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{
		users: make(map[string]*model.User),
		byID:  make(map[uint64]*model.User),
	}
}

func (f *fakeUserRepo) Create(ctx context.Context, user *model.User) error {
	f.users[user.Username] = user
	f.byID[user.ID] = user
	return nil
}
func (f *fakeUserRepo) FindByID(ctx context.Context, id uint64) (*model.User, error) {
	if u, ok := f.byID[id]; ok {
		return u, nil
	}
	return nil, gorm.ErrRecordNotFound
}
func (f *fakeUserRepo) FindByUsername(ctx context.Context, username string) (*model.User, error) {
	if u, ok := f.users[username]; ok {
		return u, nil
	}
	return nil, gorm.ErrRecordNotFound
}
func (f *fakeUserRepo) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	_, ok := f.users[username]
	return ok, nil
}
func (f *fakeUserRepo) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	for _, u := range f.users {
		if u.Email == email {
			return true, nil
		}
	}
	return false, nil
}
func (f *fakeUserRepo) ExistsByEmailExcludeID(ctx context.Context, email string, excludeID uint64) (bool, error) {
	for _, u := range f.users {
		if u.Email == email && u.ID != excludeID {
			return true, nil
		}
	}
	return false, nil
}
func (f *fakeUserRepo) Update(ctx context.Context, user *model.User) error {
	f.users[user.Username] = user
	f.byID[user.ID] = user
	return nil
}
func (f *fakeUserRepo) IncrementLoginAttempts(ctx context.Context, id uint64, maxAttempts, lockMinutes int) error {
	u := f.byID[id]
	if u == nil {
		return gorm.ErrRecordNotFound
	}
	u.LoginAttempts++
	if u.LoginAttempts >= maxAttempts {
		u.Status = model.StatusLocked
		lt := time.Now().Add(time.Duration(lockMinutes) * time.Minute)
		u.LockedUntil = &lt
	}
	return nil
}
func (f *fakeUserRepo) ResetLoginAttempts(ctx context.Context, id uint64) error {
	if u, ok := f.byID[id]; ok {
		u.LoginAttempts = 0
		u.Status = model.StatusActive
		u.LockedUntil = nil
	}
	return nil
}
func (f *fakeUserRepo) ListAdmin(ctx context.Context, q *request.AdminUserQuery, page, pageSize int) ([]model.User, int64, error) {
	var list []model.User
	for _, u := range f.users {
		list = append(list, *u)
	}
	return list, int64(len(list)), nil
}

func setupAuthTest() (AuthService, *fakeUserRepo, *jwt.Manager) {
	repo := newFakeUserRepo()
	jwtMgr := jwt.NewManager("test-secret-key-for-mock", 2, 24)
	svc := NewAuthService(repo, jwtMgr, config.AuthConfig{
		MaxLoginAttempts: 5,
		LockMinutes:      15,
	})
	return svc, repo, jwtMgr
}

func TestRegister_Success(t *testing.T) {
	svc, repo, _ := setupAuthTest()

	err := svc.Register(context.Background(), &request.RegisterRequest{
		Username: "testuser01",
		Password: "abcd1234",
		Email:    "test@example.com",
	})
	require.NoError(t, err)

	user, err := repo.FindByUsername(context.Background(), "testuser01")
	require.NoError(t, err)
	assert.Equal(t, "testuser01", user.Username)
	assert.Equal(t, "test@example.com", user.Email)
	assert.Equal(t, model.RoleStudent, user.Role)
	assert.Equal(t, model.StatusActive, user.Status)

	// 验证密码哈希
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte("abcd1234"))
	assert.NoError(t, err)
}

func TestRegister_DuplicateUsername(t *testing.T) {
	svc, _, _ := setupAuthTest()

	_ = svc.Register(context.Background(), &request.RegisterRequest{
		Username: "dupuser", Password: "abcd1234", Email: "a@b.com",
	})

	err := svc.Register(context.Background(), &request.RegisterRequest{
		Username: "dupuser", Password: "abcd5678", Email: "c@d.com",
	})
	assert.ErrorIs(t, err, apperrors.ErrUsernameExists)
}

func TestRegister_DuplicateEmail(t *testing.T) {
	svc, _, _ := setupAuthTest()

	_ = svc.Register(context.Background(), &request.RegisterRequest{
		Username: "user1", Password: "abcd1234", Email: "same@email.com",
	})

	err := svc.Register(context.Background(), &request.RegisterRequest{
		Username: "user2", Password: "abcd5678", Email: "same@email.com",
	})
	assert.ErrorIs(t, err, apperrors.ErrEmailExists)
}

func TestRegister_WeakPassword(t *testing.T) {
	svc, _, _ := setupAuthTest()

	err := svc.Register(context.Background(), &request.RegisterRequest{
		Username: "gooduser", Password: "12345", Email: "ok@test.com",
	})
	assert.ErrorIs(t, err, apperrors.ErrWeakPassword)
}

func TestLogin_Success(t *testing.T) {
	svc, repo, _ := setupAuthTest()

	// 先注册
	hash, _ := bcrypt.GenerateFromPassword([]byte("mypass123"), bcrypt.DefaultCost)
	repo.users["logintest"] = &model.User{
		ID:           1,
		Username:     "logintest",
		PasswordHash: string(hash),
		Email:        "login@test.com",
		Role:         model.RoleStudent,
		Status:       model.StatusActive,
	}
	repo.byID[1] = repo.users["logintest"]

	resp, err := svc.Login(context.Background(), &request.LoginRequest{
		Username: "logintest",
		Password: "mypass123",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, resp.Token)
	assert.Equal(t, "Bearer", resp.TokenType)
	assert.Greater(t, resp.ExpiresIn, int64(0))
}

func TestLogin_WrongPassword(t *testing.T) {
	svc, repo, _ := setupAuthTest()

	hash, _ := bcrypt.GenerateFromPassword([]byte("correct"), bcrypt.DefaultCost)
	repo.users["wrongpw"] = &model.User{
		ID:           2,
		Username:     "wrongpw",
		PasswordHash: string(hash),
		Role:         model.RoleStudent,
		Status:       model.StatusActive,
	}
	repo.byID[2] = repo.users["wrongpw"]

	_, err := svc.Login(context.Background(), &request.LoginRequest{
		Username: "wrongpw", Password: "wrong",
	})
	assert.ErrorIs(t, err, apperrors.ErrInvalidCredentials)
}

func TestLogin_AccountLocked(t *testing.T) {
	svc, repo, _ := setupAuthTest()

	lockedTime := time.Now().Add(10 * time.Minute)
	repo.users["locked"] = &model.User{
		ID: 3, Username: "locked", PasswordHash: "$2a$10$placeholder",
		Role: model.RoleStudent, Status: model.StatusLocked, LockedUntil: &lockedTime,
	}
	repo.byID[3] = repo.users["locked"]

	_, err := svc.Login(context.Background(), &request.LoginRequest{
		Username: "locked", Password: "anything",
	})
	assert.ErrorIs(t, err, apperrors.ErrAccountLocked)
}

func TestLogin_AccountDisabled(t *testing.T) {
	svc, repo, _ := setupAuthTest()

	hash, _ := bcrypt.GenerateFromPassword([]byte("mypass123"), bcrypt.DefaultCost)
	repo.users["disabled"] = &model.User{
		ID: 5, Username: "disabled", PasswordHash: string(hash),
		Role: model.RoleStudent, Status: model.StatusDisabled,
	}
	repo.byID[5] = repo.users["disabled"]

	_, err := svc.Login(context.Background(), &request.LoginRequest{
		Username: "disabled", Password: "mypass123",
	})
	assert.ErrorIs(t, err, apperrors.ErrAccountDisabled)
}

func TestLogin_LockAfterMaxAttempts(t *testing.T) {
	svc, repo, _ := setupAuthTest()

	hash, _ := bcrypt.GenerateFromPassword([]byte("correct"), bcrypt.DefaultCost)
	repo.users["lockme"] = &model.User{
		ID: 4, Username: "lockme", PasswordHash: string(hash),
		Role: model.RoleStudent, Status: model.StatusActive,
	}
	repo.byID[4] = repo.users["lockme"]

	// 连续 5 次错误密码
	for i := 0; i < 5; i++ {
		_, _ = svc.Login(context.Background(), &request.LoginRequest{
			Username: "lockme", Password: "wrong",
		})
	}

	// 第 6 次应报账号锁定
	_, err := svc.Login(context.Background(), &request.LoginRequest{
		Username: "lockme", Password: "correct",
	})
	assert.ErrorIs(t, err, apperrors.ErrAccountLocked)
}

func TestLogin_UserNotFound(t *testing.T) {
	svc, _, _ := setupAuthTest()

	_, err := svc.Login(context.Background(), &request.LoginRequest{
		Username: "nobody", Password: "anything",
	})
	assert.ErrorIs(t, err, apperrors.ErrInvalidCredentials)
}
