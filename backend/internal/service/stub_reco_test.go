package service

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/employment-center/campus-recruitment/internal/dto/request"
	"github.com/employment-center/campus-recruitment/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ginCtx() *gin.Context {
	c, _ := gin.CreateTestContext(nil)
	c.Request = httptest.NewRequest("GET", "/", nil)
	return c
}

func TestCareerTalkService_List(t *testing.T) {
	ct := &fakeCareerTalkRepo{talks: map[uint64]*model.CareerTalk{
		1: {ID: 1, Title: "宣讲", PublishStatus: model.PublishPublished},
	}}
	cal := newFakeCalendarRepo()
	svc := NewCareerTalkService(ct, cal)

	_, total, _, _, err := svc.List(context.Background(), &request.CareerTalkQuery{}, 1)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
}

func TestCareerTalkService_GetByID(t *testing.T) {
	ct := &fakeCareerTalkRepo{talks: map[uint64]*model.CareerTalk{
		1: {ID: 1, Title: "宣讲", PublishStatus: model.PublishPublished},
	}}
	svc := NewCareerTalkService(ct, newFakeCalendarRepo())

	r, err := svc.GetByID(context.Background(), 1, 1)
	require.NoError(t, err)
	assert.NotNil(t, r)

	_, err = svc.GetByID(context.Background(), 999, 1)
	assert.Error(t, err)
}

func TestCareerTalkService_ListUpcoming24h(t *testing.T) {
	svc := NewCareerTalkService(&fakeCareerTalkRepo{talks: map[uint64]*model.CareerTalk{}}, newFakeCalendarRepo())
	_, err := svc.ListUpcomingWithin24h(context.Background())
	require.NoError(t, err)
}

func TestCareerTalkService_ListHotCompanies(t *testing.T) {
	svc := NewCareerTalkService(&fakeCareerTalkRepo{talks: map[uint64]*model.CareerTalk{}}, newFakeCalendarRepo())
	_, err := svc.ListHotCompanies(context.Background(), 0)
	require.NoError(t, err)
	_, err = svc.ListHotCompanies(context.Background(), 5)
	require.NoError(t, err)
}

func TestJobFairService_List(t *testing.T) {
	jf := &fakeJobFairRepo{fairs: map[uint64]*model.JobFair{
		1: {ID: 1, Title: "双选", PublishStatus: model.PublishPublished},
	}}
	svc := NewJobFairService(jf, newFakeCalendarRepo())

	_, total, _, _, err := svc.List(context.Background(), &request.JobFairQuery{}, 1)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
}

func TestJobFairService_GetByID(t *testing.T) {
	jf := &fakeJobFairRepo{fairs: map[uint64]*model.JobFair{
		1: {ID: 1, Title: "双选", PublishStatus: model.PublishPublished},
	}}
	svc := NewJobFairService(jf, newFakeCalendarRepo())

	r, err := svc.GetByID(context.Background(), 1, 1)
	require.NoError(t, err)
	assert.NotNil(t, r)

	_, err = svc.GetByID(context.Background(), 999, 1)
	assert.Error(t, err)
}

func TestRecommendationService_List(t *testing.T) {
	user, pref, ct, jf, cal := newFakeUserRepo(),
		&fakePreferenceRepo{prefs: map[uint64]*model.UserPreference{}},
		&fakeCareerTalkRepo{talks: map[uint64]*model.CareerTalk{}},
		&fakeJobFairRepo{fairs: map[uint64]*model.JobFair{}},
		newFakeCalendarRepo()

	svc := NewRecommendationService(user, pref, ct, jf, cal)
	r, err := svc.List(context.Background(), 0, ginCtx())
	require.NoError(t, err)
	assert.NotNil(t, r)
}
