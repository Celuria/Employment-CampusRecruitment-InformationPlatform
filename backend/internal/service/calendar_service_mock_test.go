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
)

func setupCalendarTest() (CalendarService, *fakeCalendarRepo, *fakeCareerTalkRepo, *fakeJobFairRepo, *fakePreferenceRepo, *fakeReminderService) {
	calRepo := newFakeCalendarRepo()
	ct := &fakeCareerTalkRepo{talks: make(map[uint64]*model.CareerTalk)}
	jf := &fakeJobFairRepo{fairs: make(map[uint64]*model.JobFair)}
	pref := &fakePreferenceRepo{prefs: make(map[uint64]*model.UserPreference)}
	reminderSvc := &fakeReminderService{}
	svc := NewCalendarService(calRepo, ct, jf, pref, reminderSvc)
	return svc, calRepo, ct, jf, pref, reminderSvc
}

func TestCalendar_List(t *testing.T) {
	svc, calRepo, _, _, _, _ := setupCalendarTest()

	now := time.Now()
	ctx := context.Background()
	_ = calRepo.Create(ctx, &model.CalendarEvent{
		UserID: 1, EventType: model.EventTypeCareerTalk, RefID: 1,
		Title: "宣讲", StartTime: now, Location: "线上",
	})

	c, _ := gin.CreateTestContext(nil)
	c.Request = httptest.NewRequest("GET", "/?startDate=&endDate=&eventType=", nil)
	result, err := svc.List(context.Background(), 1, c)
	require.NoError(t, err)
	assert.Len(t, result, 1)
}

func TestCalendar_Create(t *testing.T) {
	svc, _, ct, _, pref, _ := setupCalendarTest()

	now := time.Now()
	ct.talks[1] = &model.CareerTalk{
		ID: 1, Title: "测试宣讲", Company: "华为", Location: "深圳",
		StartTime: now.Add(24 * time.Hour), Format: model.FormatOffline,
	}
	pref.prefs[1] = &model.UserPreference{
		UserID: 1, RemindBefore: model.JSONStrings{"1d", "1h"},
	}

	result, err := svc.Create(context.Background(), 1, &request.CreateCalendarEventRequest{
		EventType: "career_talk", RefID: 1, CustomNote: "备注",
	})
	require.NoError(t, err)
	assert.NotNil(t, result)
}

func TestCalendar_Create_JobFair(t *testing.T) {
	svc, _, _, jf, pref, _ := setupCalendarTest()

	now := time.Now()
	jf.fairs[100] = &model.JobFair{
		ID: 100, Title: "双选会测试", StartDate: now.Add(48 * time.Hour),
		Location: "体育馆", PublishStatus: model.PublishPublished,
	}
	pref.prefs[1] = &model.UserPreference{UserID: 1, RemindBefore: model.JSONStrings{"1d"}}

	result, err := svc.Create(context.Background(), 1, &request.CreateCalendarEventRequest{
		EventType: "job_fair", RefID: 100,
	})
	require.NoError(t, err)
	assert.NotNil(t, result)
}

func TestCalendar_Create_InvalidEventType(t *testing.T) {
	svc, _, _, _, _, _ := setupCalendarTest()
	_, err := svc.Create(context.Background(), 1, &request.CreateCalendarEventRequest{
		EventType: "invalid_type", RefID: 1,
	})
	assert.Error(t, err)
}

func TestCalendar_Create_Duplicate(t *testing.T) {
	svc, calRepo, ct, _, _, _ := setupCalendarTest()

	ct.talks[1] = &model.CareerTalk{ID: 1, Title: "A", Company: "B", Location: "C",
		StartTime: time.Now().Add(time.Hour), Format: model.FormatOffline}

	_ = calRepo.Create(context.Background(), &model.CalendarEvent{
		UserID: 1, EventType: model.EventTypeCareerTalk, RefID: 1,
		Title: "A", StartTime: time.Now(), Location: "C",
	})

	_, err := svc.Create(context.Background(), 1, &request.CreateCalendarEventRequest{
		EventType: "career_talk", RefID: 1,
	})
	assert.Error(t, err)
}

func TestCalendar_Update(t *testing.T) {
	svc, calRepo, _, _, _, _ := setupCalendarTest()

	ctx := context.Background()
	_ = calRepo.Create(ctx, &model.CalendarEvent{
		UserID: 1, EventType: model.EventTypeCareerTalk, RefID: 1,
		Title: "Old", StartTime: time.Now(), RemindBefore: model.JSONStrings{"1d"},
	})

	event, _ := calRepo.FindByID(ctx, 1, 1)
	result, err := svc.Update(ctx, 1, event.ID, &request.UpdateCalendarEventRequest{
		CustomNote:   "新备注",
		RemindBefore: []string{"3d"},
	})
	require.NoError(t, err)
	assert.NotNil(t, result)
}

func TestCalendar_Delete(t *testing.T) {
	svc, calRepo, _, _, _, _ := setupCalendarTest()

	ctx := context.Background()
	_ = calRepo.Create(ctx, &model.CalendarEvent{
		UserID: 1, EventType: model.EventTypeCareerTalk, RefID: 1,
		Title: "ToDelete", StartTime: time.Now(),
	})

	event, _ := calRepo.FindByID(ctx, 1, 1)
	err := svc.Delete(ctx, 1, event.ID)
	require.NoError(t, err)

	_, err = calRepo.FindByID(ctx, 1, event.ID)
	assert.Error(t, err)
}

func TestCalendar_Delete_NotFound(t *testing.T) {
	svc, _, _, _, _, _ := setupCalendarTest()
	err := svc.Delete(context.Background(), 1, 999)
	assert.Error(t, err)
}

func TestCalendar_ResolveRemindBefore(t *testing.T) {
	svc, _, _, _, pref, _ := setupCalendarTest()
	cs := svc.(*calendarService)

	// 传入值优先
	result := cs.resolveRemindBefore(context.Background(), 1, []string{"1h"})
	assert.Equal(t, model.JSONStrings{"1h"}, result)

	// 偏好值
	pref.prefs[1] = &model.UserPreference{UserID: 1, RemindBefore: model.JSONStrings{"3d"}}
	result = cs.resolveRemindBefore(context.Background(), 1, nil)
	assert.Equal(t, model.JSONStrings{"3d"}, result)

	// 都无 → 默认 1d
	result = cs.resolveRemindBefore(context.Background(), 999, nil)
	assert.Equal(t, model.JSONStrings{"1d"}, result)
}
