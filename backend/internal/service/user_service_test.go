package service

import (
	"testing"
	"time"

	"github.com/employment-center/campus-recruitment/internal/model"
	"github.com/stretchr/testify/assert"
)

func TestToProfileResponse(t *testing.T) {
	now := time.Now()
	user := &model.User{
		ID:              1,
		Username:        "testuser",
		Name:            "张三",
		Email:           "zhangsan@example.com",
		College:         "计算机学院",
		Major:           "软件工程",
		Grade:           "2022级",
		TargetPositions: model.JSONStrings{"Java开发", "前端开发"},
		Phone:           "13800138000",
		Role:            model.RoleStudent,
		Status:          model.StatusActive,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	resp := toProfileResponse(user)
	assert.Equal(t, uint64(1), resp.ID)
	assert.Equal(t, "testuser", resp.Username)
	assert.Equal(t, "张三", resp.Name)
	assert.Equal(t, "zhangsan@example.com", resp.Email)
	assert.Equal(t, "计算机学院", resp.College)
	assert.Equal(t, "软件工程", resp.Major)
	assert.Equal(t, "2022级", resp.Grade)
	assert.Equal(t, []string{"Java开发", "前端开发"}, resp.TargetPositions)
	assert.Equal(t, "13800138000", resp.Phone)
	assert.Equal(t, string(model.RoleStudent), resp.Role)
	assert.Equal(t, string(model.StatusActive), resp.Status)
	assert.True(t, resp.ProfileCompleted)
	assert.Equal(t, now, resp.CreatedAt)
	assert.Equal(t, now, resp.UpdatedAt)

	// 资料不完整
	user2 := &model.User{ID: 2, Username: "newbie", Role: model.RoleStudent, Status: model.StatusActive}
	resp2 := toProfileResponse(user2)
	assert.False(t, resp2.ProfileCompleted)
	assert.Equal(t, []string{}, resp2.TargetPositions)

	// nil positions → empty slice
	user3 := &model.User{
		ID: 3, Username: "emptypos", Name: "李四", College: "经管学院", Major: "会计",
		Role: model.RoleStudent, Status: model.StatusActive,
	}
	resp3 := toProfileResponse(user3)
	assert.False(t, resp3.ProfileCompleted) // TargetPositions 为空, 所以 ProfileCompleted=false
	assert.Equal(t, []string{}, resp3.TargetPositions)
}

func TestToPreferenceResponse(t *testing.T) {
	updatedAt := time.Now()
	pref := &model.UserPreference{
		UserID:             1,
		TargetPositions:    model.JSONStrings{"后端开发"},
		PreferredCities:    model.JSONStrings{"北京", "上海"},
		PreferredCompanies: model.JSONStrings{"字节跳动"},
		FocusCompanies:     model.JSONStrings{"华为", "腾讯"},
		RemindBefore:       model.JSONStrings{"1d", "3d"},
		UpdatedAt:          updatedAt,
	}

	resp := toPreferenceResponse(pref)
	assert.Equal(t, []string{"后端开发"}, resp.TargetPositions)
	assert.Equal(t, []string{"北京", "上海"}, resp.PreferredCities)
	assert.Equal(t, []string{"字节跳动"}, resp.PreferredCompanies)
	assert.Equal(t, []string{"华为", "腾讯"}, resp.FocusCompanies)
	assert.Equal(t, []string{"1d", "3d"}, resp.RemindBefore)
	assert.NotNil(t, resp.UpdatedAt)
	assert.True(t, updatedAt.Equal(*resp.UpdatedAt))

	// nil fields → empty slices
	pref2 := &model.UserPreference{UserID: 2}
	resp2 := toPreferenceResponse(pref2)
	assert.Equal(t, []string{}, resp2.TargetPositions)
	assert.Equal(t, []string{}, resp2.PreferredCities)
}

func TestToPreferenceResponseFromUser(t *testing.T) {
	user := &model.User{
		ID:              1,
		Username:        "user1",
		TargetPositions: model.JSONStrings{"产品经理", "数据分析"},
	}

	resp := toPreferenceResponseFromUser(user)
	assert.Equal(t, []string{"产品经理", "数据分析"}, resp.TargetPositions)
	assert.Equal(t, []string{}, resp.PreferredCities)
	assert.Equal(t, []string{}, resp.PreferredCompanies)
	assert.Equal(t, []string{}, resp.FocusCompanies)
	assert.Equal(t, []string{"1d"}, resp.RemindBefore)
	assert.Nil(t, resp.UpdatedAt)
}

func TestDefaultPreferenceResponse(t *testing.T) {
	resp := defaultPreferenceResponse()
	assert.Equal(t, []string{}, resp.TargetPositions)
	assert.Equal(t, []string{}, resp.PreferredCities)
	assert.Equal(t, []string{}, resp.PreferredCompanies)
	assert.Equal(t, []string{}, resp.FocusCompanies)
	assert.Equal(t, []string{"1d"}, resp.RemindBefore)
	assert.Nil(t, resp.UpdatedAt)
}

func TestStringsOrEmpty(t *testing.T) {
	tests := []struct {
		name string
		v    model.JSONStrings
		want []string
	}{
		{"nil → empty", nil, []string{}},
		{"values", model.JSONStrings{"a", "b"}, []string{"a", "b"}},
		{"single", model.JSONStrings{"x"}, []string{"x"}},
		{"empty json strings", model.JSONStrings{}, []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, stringsOrEmpty(tt.v))
		})
	}
}
