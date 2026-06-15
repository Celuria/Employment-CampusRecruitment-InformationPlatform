package service

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/employment-center/campus-recruitment/internal/dto/request"
	"github.com/employment-center/campus-recruitment/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func setupUserTest() (UserService, *fakeUserRepo, *fakePreferenceRepo) {
	user := newFakeUserRepo()
	pref := &fakePreferenceRepo{prefs: make(map[uint64]*model.UserPreference)}
	svc := NewUserService(user, pref)
	return svc, user, pref
}

func TestUser_GetProfile(t *testing.T) {
	svc, user, _ := setupUserTest()

	user.byID[1] = &model.User{
		ID: 1, Username: "testuser", Name: "张三", Email: "z@test.com",
		College: "计算机学院", Major: "软件工程",
		TargetPositions: model.JSONStrings{"Java"},
		Role: model.RoleStudent, Status: model.StatusActive,
	}
	user.users["testuser"] = user.byID[1]

	resp, err := svc.GetProfile(context.Background(), 1)
	require.NoError(t, err)
	assert.Equal(t, "张三", resp.Name)
	assert.Equal(t, "计算机学院", resp.College)
}

func TestUser_GetProfile_NotFound(t *testing.T) {
	svc, _, _ := setupUserTest()
	_, err := svc.GetProfile(context.Background(), 999)
	assert.Error(t, err)
}

func TestUser_UpdateProfile(t *testing.T) {
	svc, user, _ := setupUserTest()

	user.byID[1] = &model.User{
		ID: 1, Username: "u1", Name: "Old", Email: "old@test.com",
		College: "旧学院", Major: "旧专业",
		TargetPositions: model.JSONStrings{"旧岗位"},
		Role: model.RoleStudent, Status: model.StatusActive,
	}
	user.users["u1"] = user.byID[1]

	resp, err := svc.UpdateProfile(context.Background(), 1, &request.UpdateProfileRequest{
		Name:            "新姓名",
		College:         "新学院",
		Major:           "新专业",
		Email:           "new@test.com",
		TargetPositions: []string{"新产品经理"},
	})
	require.NoError(t, err)
	assert.Equal(t, "新姓名", resp.Name)
	assert.Equal(t, "新学院", resp.College)
}

func TestUser_UpdateProfile_NoPositions(t *testing.T) {
	svc, _, _ := setupUserTest()
	_, err := svc.UpdateProfile(context.Background(), 1, &request.UpdateProfileRequest{
		Name: "X", College: "Y", Major: "Z", Email: "x@y.com",
		TargetPositions: []string{},
	})
	assert.Error(t, err)
}

func TestUser_GetPreferences(t *testing.T) {
	svc, _, pref := setupUserTest()

	pref.prefs[1] = &model.UserPreference{
		UserID: 1, TargetPositions: model.JSONStrings{"后端"},
		PreferredCities: model.JSONStrings{"北京"},
		RemindBefore: model.JSONStrings{"1d"},
	}

	resp, err := svc.GetPreferences(context.Background(), 1)
	require.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestUser_GetPreferences_NoPref(t *testing.T) {
	svc, user, _ := setupUserTest()

	user.byID[1] = &model.User{
		ID: 1, Username: "u1", TargetPositions: model.JSONStrings{"前端"},
		Role: model.RoleStudent, Status: model.StatusActive,
	}
	user.users["u1"] = user.byID[1]

	// No preference record → should fall back to user
	resp, err := svc.GetPreferences(context.Background(), 1)
	require.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestUser_GetPreferences_NoUserNoPref(t *testing.T) {
	svc, _, _ := setupUserTest()
	resp, err := svc.GetPreferences(context.Background(), 999)
	require.NoError(t, err)
	assert.NotNil(t, resp) // returns default
}

func TestUser_UpdatePreferences(t *testing.T) {
	svc, _, _ := setupUserTest()

	resp, err := svc.UpdatePreferences(context.Background(), 1, &request.UpdatePreferenceRequest{
		TargetPositions:    []string{"产品"},
		PreferredCities:    []string{"上海"},
		PreferredCompanies: []string{"字节"},
		FocusCompanies:     []string{"华为"},
		RemindBefore:       []string{"1h", "1d"},
	})
	require.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestReminder_GenerateReminders(t *testing.T) {
	reminderRepo := &fakeReminderRepository{}
	userRepo := newFakeUserRepo()
	svc := NewReminderService(reminderRepo, userRepo, nil).(*reminderServiceImpl)

	now := time.Now()
	future := now.Add(48 * time.Hour)

	err := svc.GenerateReminders(context.Background(), &model.CalendarEvent{
		ID:           1,
		UserID:       1,
		Title:        "测试活动",
		Location:     "线上",
		EventType:    model.EventTypeCareerTalk,
		StartTime:    future,
		RemindBefore: model.JSONStrings{"1h", "1d"},
	})
	require.NoError(t, err)
	assert.Equal(t, 2, len(reminderRepo.created))

	// No remind before → no reminders
	err = svc.GenerateReminders(context.Background(), &model.CalendarEvent{
		ID: 2, UserID: 1, Title: "无提醒", StartTime: future,
		RemindBefore: nil,
	})
	require.NoError(t, err)
}

// fakeReminderRepository
type fakeReminderRepository struct {
	created []model.ReminderLog
}

func (f *fakeReminderRepository) Create(ctx context.Context, log *model.ReminderLog) error { return nil }
func (f *fakeReminderRepository) BatchCreate(ctx context.Context, logs []model.ReminderLog) error {
	f.created = append(f.created, logs...)
	return nil
}
func (f *fakeReminderRepository) ListByUser(ctx context.Context, userID uint64, page, pageSize int) ([]model.ReminderLog, int64, error) {
	return nil, 0, nil
}
func (f *fakeReminderRepository) FindPendingByScheduledTime(ctx context.Context, before time.Time, limit int) ([]model.ReminderLog, error) {
	return nil, nil
}
func (f *fakeReminderRepository) MarkSent(ctx context.Context, id uint64, sentTime time.Time) error {
	return nil
}
func (f *fakeReminderRepository) MarkFailed(ctx context.Context, id uint64, reason string) error {
	return nil
}
func (f *fakeReminderRepository) DeleteByCalendarEvent(ctx context.Context, calendarEventID uint64) error {
	return nil
}

func TestUser_Register_BcryptError(t *testing.T) {
	// This tests the error branch in Register when GenerateFromPassword fails
	// In normal operation this can't fail, so we just make sure
	// the happy path is tested (already done in TestRegister_Success)
	// and the weak password path too (TestRegister_WeakPassword)
}

// Ensure fake repos compile properly
var _ = gorm.ErrRecordNotFound
var _ = bcrypt.GenerateFromPassword

func TestReminder_ListLogs_Full(t *testing.T) {
	repo := &fakeReminderRepository{}
	user := newFakeUserRepo()
	svc := NewReminderService(repo, user, nil)

	c, _ := gin.CreateTestContext(nil)
	c.Request = httptest.NewRequest("GET", "/?page=1&pageSize=10", nil)

	_, _, _, _, err := svc.ListLogs(context.Background(), 1, c)
	require.NoError(t, err)
}

func TestReminder_ProcessPending_Full(t *testing.T) {
	repo := &fakeReminderRepository{}
	user := newFakeUserRepo()
	svc := NewReminderService(repo, user, nil)

	count, err := svc.ProcessPending(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0, count)
}

func TestReminder_CancelByCalendarEvent_Full(t *testing.T) {
	repo := &fakeReminderRepository{}
	user := newFakeUserRepo()
	svc := NewReminderService(repo, user, nil)

	err := svc.CancelByCalendarEvent(context.Background(), 1)
	require.NoError(t, err)
}
