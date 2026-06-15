package service

import (
	"context"
	"testing"
	"time"

	"github.com/employment-center/campus-recruitment/internal/dto/request"
	"github.com/employment-center/campus-recruitment/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupAdminTest() (AdminService, *fakeCareerTalkRepo, *fakeJobFairRepo, *fakeUserRepo, *fakeSyncLogRepo) {
	careerTalk := &fakeCareerTalkRepo{talks: make(map[uint64]*model.CareerTalk)}
	jobFair := &fakeJobFairRepo{fairs: make(map[uint64]*model.JobFair)}
	user := newFakeUserRepo()
	auditLog := &fakeAuditLogRepo{}
	syncLog := &fakeSyncLogRepo{}
	svc := NewAdminService(careerTalk, jobFair, user, auditLog, syncLog)
	return svc, careerTalk, jobFair, user, syncLog
}

func TestAdmin_ListCareerTalks(t *testing.T) {
	svc, ct, _, _, _ := setupAdminTest()

	now := time.Now()
	ct.talks[1] = &model.CareerTalk{ID: 1, Title: "宣讲A", Company: "华为", StartTime: now, PublishStatus: model.PublishPublished}
	ct.talks[2] = &model.CareerTalk{ID: 2, Title: "宣讲B", Company: "腾讯", StartTime: now, PublishStatus: model.PublishDraft}

	list, total, page, pageSize, err := svc.ListCareerTalks(context.Background(), &request.AdminCareerTalkQuery{
		CareerTalkQuery: request.CareerTalkQuery{Page: 1, PageSize: 10},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Equal(t, 1, page)
	assert.Equal(t, 10, pageSize)
	assert.Len(t, list, 2)
}

func TestAdmin_CreateCareerTalk(t *testing.T) {
	svc, ct, _, _, _ := setupAdminTest()

	result, err := svc.CreateCareerTalk(context.Background(), 1, &request.AdminCareerTalkCreateRequest{
		Title:       "新宣讲会",
		Company:     "字节跳动",
		StartTime:   "2026-06-20T14:00:00",
		Campus:      "nanhu",
		Venue:       "博学楼A101",
		Format:      "offline",
		Positions:   []string{"Java开发"},
		IndustryCode: "internet",
		CompanySize: "10000人以上",
	}, "127.0.0.1")
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 1, len(ct.talks))
}

func TestAdmin_CreateCareerTalk_BadStartTime(t *testing.T) {
	svc, _, _, _, _ := setupAdminTest()
	_, err := svc.CreateCareerTalk(context.Background(), 1, &request.AdminCareerTalkCreateRequest{
		Title: "bad", Company: "X", StartTime: "not-a-date",
	}, "127.0.0.1")
	assert.Error(t, err)
}

func TestAdmin_ListJobFairs(t *testing.T) {
	svc, _, jf, _, _ := setupAdminTest()

	now := time.Now()
	jf.fairs[100] = &model.JobFair{ID: 100, Title: "双选A", StartDate: now, PublishStatus: model.PublishPublished}

	list, total, _, _, err := svc.ListJobFairs(context.Background(), &request.AdminJobFairQuery{
		JobFairQuery: request.JobFairQuery{Page: 1, PageSize: 10},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, list, 1)
}

func TestAdmin_CreateJobFair(t *testing.T) {
	svc, _, jf, _, _ := setupAdminTest()

	result, err := svc.CreateJobFair(context.Background(), 1, &request.AdminJobFairCreateRequest{
		Title:       "新双选会",
		StartDate:   "2026-06-20",
		Campus:      "nanhu",
		Venue:       "体育馆",
		Description: "大型招聘会",
	}, "127.0.0.1")
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 1, len(jf.fairs))
}

func TestAdmin_CreateJobFair_BadDate(t *testing.T) {
	svc, _, _, _, _ := setupAdminTest()
	_, err := svc.CreateJobFair(context.Background(), 1, &request.AdminJobFairCreateRequest{
		Title: "bad", StartDate: "invalid",
	}, "127.0.0.1")
	assert.Error(t, err)
}

func TestAdmin_BatchCareerTalkStatus(t *testing.T) {
	svc, ct, _, _, _ := setupAdminTest()

	ct.talks[1] = &model.CareerTalk{ID: 1, Title: "A", PublishStatus: model.PublishDraft}
	ct.talks[2] = &model.CareerTalk{ID: 2, Title: "B", PublishStatus: model.PublishDraft}

	err := svc.BatchCareerTalkStatus(context.Background(), 1, &request.BatchPublishStatusRequest{
		IDs:           []uint64{1, 2},
		PublishStatus: "published",
	}, "127.0.0.1")
	require.NoError(t, err)
	assert.Equal(t, model.PublishPublished, ct.talks[1].PublishStatus)
	assert.Equal(t, model.PublishPublished, ct.talks[2].PublishStatus)
}

func TestAdmin_ListUsers(t *testing.T) {
	svc, _, _, user, _ := setupAdminTest()

	user.byID[1] = &model.User{ID: 1, Username: "user1", Role: model.RoleStudent, Status: model.StatusActive}
	user.users["user1"] = user.byID[1]

	list, total, _, _, err := svc.ListUsers(context.Background(), &request.AdminUserQuery{Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, list, 1)
}

func TestAdmin_CreateUser(t *testing.T) {
	svc, _, _, user, _ := setupAdminTest()

	result, err := svc.CreateUser(context.Background(), 1, &request.AdminUserCreateRequest{
		Username: "newuser",
		Password: "abcd1234",
		Email:    "new@test.com",
		Name:     "新用户",
		Role:     "student",
	}, "127.0.0.1")
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 1, len(user.users))
}

func TestAdmin_CreateUser_DuplicateUsername(t *testing.T) {
	svc, _, _, user, _ := setupAdminTest()

	user.users["dup"] = &model.User{ID: 1, Username: "dup", Email: "a@b.com"}
	user.byID[1] = user.users["dup"]

	_, err := svc.CreateUser(context.Background(), 1, &request.AdminUserCreateRequest{
		Username: "dup", Password: "abcd1234", Email: "c@d.com", Role: "student",
	}, "127.0.0.1")
	assert.Error(t, err)
}

func TestAdmin_UpdateUserStatus(t *testing.T) {
	svc, _, _, user, _ := setupAdminTest()

	user.byID[10] = &model.User{ID: 10, Username: "u10", Status: model.StatusActive, Role: model.RoleStudent}
	user.users["u10"] = user.byID[10]

	err := svc.UpdateUserStatus(context.Background(), 2, 10, &request.AdminUserStatusRequest{Status: "disabled"}, "127.0.0.1")
	require.NoError(t, err)
	assert.Equal(t, model.StatusDisabled, user.byID[10].Status)
}

func TestAdmin_UpdateUserStatus_SelfDisable(t *testing.T) {
	svc, _, _, user, _ := setupAdminTest()

	user.byID[1] = &model.User{ID: 1, Username: "admin", Role: model.RoleAdmin, Status: model.StatusActive}
	user.users["admin"] = user.byID[1]

	err := svc.UpdateUserStatus(context.Background(), 1, 1, &request.AdminUserStatusRequest{Status: "disabled"}, "127.0.0.1")
	assert.Error(t, err)
}

func TestAdmin_ResetPassword(t *testing.T) {
	svc, _, _, user, _ := setupAdminTest()

	user.byID[1] = &model.User{ID: 1, Username: "u1", Role: model.RoleStudent, Status: model.StatusActive}
	user.users["u1"] = user.byID[1]

	err := svc.ResetUserPassword(context.Background(), 2, 1, &request.AdminResetPasswordRequest{NewPassword: "newpass123"}, "127.0.0.1")
	require.NoError(t, err)
	assert.NotEmpty(t, user.byID[1].PasswordHash)
}

func TestAdmin_ListSyncLogs(t *testing.T) {
	svc, _, _, _, sl := setupAdminTest()

	sl.logs = append(sl.logs, model.SyncLog{TaskID: "t1", Status: "success"})

	list, total, _, _, err := svc.ListSyncLogs(context.Background(), &request.SyncLogQuery{Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, list, 1)
}

func TestAdmin_ListAuditLogs(t *testing.T) {
	svc, _, _, user, _ := setupAdminTest()

	user.byID[1] = &model.User{ID: 1, Username: "admin", Name: "管理员"}
	user.users["admin"] = user.byID[1]

	list, total, _, _, err := svc.ListAuditLogs(context.Background(), &request.AuditLogQuery{Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(0), total)
	assert.Len(t, list, 0)
}

func TestAdmin_TriggerSync(t *testing.T) {
	svc, ct, jf, _, sl := setupAdminTest()

	ct.talks[1] = &model.CareerTalk{ID: 1, Title: "T", PublishStatus: model.PublishPublished}
	jf.fairs[1] = &model.JobFair{ID: 1, Title: "F", PublishStatus: model.PublishPublished}

	result, err := svc.TriggerSync(context.Background(), 1, &request.SyncTriggerRequest{SourceType: "all"}, "127.0.0.1")
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 1, len(sl.logs))
}

func TestAdmin_UpdateCareerTalk(t *testing.T) {
	svc, ct, _, _, _ := setupAdminTest()

	now := time.Now()
	ct.talks[1] = &model.CareerTalk{
		ID: 1, Title: "Old", Company: "OldCo", StartTime: now,
		Location: "OldLoc", Format: model.FormatOffline, PublishStatus: model.PublishDraft,
	}

	newTitle := "Updated Title"
	result, err := svc.UpdateCareerTalk(context.Background(), 1, 1, &request.AdminCareerTalkUpdateRequest{
		Title:         &newTitle,
		PublishStatus: strPtr("published"),
	}, "127.0.0.1")
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Updated Title", ct.talks[1].Title)
	assert.Equal(t, model.PublishPublished, ct.talks[1].PublishStatus)
}

func TestAdmin_UpdateJobFair(t *testing.T) {
	svc, _, jf, _, _ := setupAdminTest()

	jf.fairs[100] = &model.JobFair{
		ID: 100, Title: "Old Fair", StartDate: time.Now(), Location: "Old",
		PublishStatus: model.PublishDraft,
	}

	newTitle := "Updated Fair"
	result, err := svc.UpdateJobFair(context.Background(), 1, 100, &request.AdminJobFairUpdateRequest{
		Title: &newTitle,
	}, "127.0.0.1")
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Updated Fair", jf.fairs[100].Title)
}

func TestAdmin_DeleteCareerTalk(t *testing.T) {
	svc, ct, _, _, _ := setupAdminTest()

	ct.talks[1] = &model.CareerTalk{ID: 1, Title: "ToDelete"}
	err := svc.DeleteCareerTalk(context.Background(), 1, 1, "127.0.0.1")
	require.NoError(t, err)
	assert.Empty(t, ct.talks)
}

func TestAdmin_DeleteJobFair(t *testing.T) {
	svc, _, jf, _, _ := setupAdminTest()

	jf.fairs[100] = &model.JobFair{ID: 100, Title: "FairToDelete"}
	err := svc.DeleteJobFair(context.Background(), 1, 100, "127.0.0.1")
	require.NoError(t, err)
	assert.Empty(t, jf.fairs)
}

func TestAdmin_BatchJobFairStatus(t *testing.T) {
	svc, _, jf, _, _ := setupAdminTest()

	jf.fairs[1] = &model.JobFair{ID: 1, Title: "F1", PublishStatus: model.PublishDraft}
	jf.fairs[2] = &model.JobFair{ID: 2, Title: "F2", PublishStatus: model.PublishDraft}

	err := svc.BatchJobFairStatus(context.Background(), 1, &request.BatchPublishStatusRequest{
		IDs: []uint64{1, 2}, PublishStatus: "published",
	}, "127.0.0.1")
	require.NoError(t, err)
}

func TestAdmin_UpdateUser(t *testing.T) {
	svc, _, _, user, _ := setupAdminTest()

	user.byID[1] = &model.User{ID: 1, Username: "u1", Name: "Old", Role: model.RoleStudent, Status: model.StatusActive}
	user.users["u1"] = user.byID[1]

	newName := "NewName"
	result, err := svc.UpdateUser(context.Background(), 2, 1, &request.AdminUserUpdateRequest{
		Name: &newName,
	}, "127.0.0.1")
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "NewName", user.byID[1].Name)
}

func strPtr(s string) *string { return &s }
