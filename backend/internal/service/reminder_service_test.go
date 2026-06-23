package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCalculateScheduledTime(t *testing.T) {
	// 使用固定时间方便断言
	baseTime := time.Date(2026, 6, 15, 14, 0, 0, 0, time.UTC)

	tests := []struct {
		name         string
		startTime    time.Time
		remindBefore string
		want         time.Time
	}{
		{
			name:         "1h before",
			startTime:    baseTime,
			remindBefore: "1h",
			want:         baseTime.Add(-1 * time.Hour),
		},
		{
			name:         "1d before",
			startTime:    baseTime,
			remindBefore: "1d",
			want:         baseTime.Add(-24 * time.Hour),
		},
		{
			name:         "3d before",
			startTime:    baseTime,
			remindBefore: "3d",
			want:         baseTime.Add(-72 * time.Hour),
		},
		{
			name:         "unknown defaults to 1d",
			startTime:    baseTime,
			remindBefore: "unknown",
			want:         baseTime.Add(-24 * time.Hour),
		},
		{
			name:         "empty defaults to 1d",
			startTime:    baseTime,
			remindBefore: "",
			want:         baseTime.Add(-24 * time.Hour),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calculateScheduledTime(tt.startTime, tt.remindBefore)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestAddRemindBefore(t *testing.T) {
	scheduledTime := time.Date(2026, 6, 15, 13, 0, 0, 0, time.UTC)

	tests := []struct {
		name          string
		scheduledTime time.Time
		remindBefore  string
		want          time.Time
	}{
		{"1h add back", scheduledTime, "1h", scheduledTime.Add(1 * time.Hour)},
		{"1d add back", scheduledTime, "1d", scheduledTime.Add(24 * time.Hour)},
		{"3d add back", scheduledTime, "3d", scheduledTime.Add(72 * time.Hour)},
		{"unknown default 1d", scheduledTime, "unknown", scheduledTime.Add(24 * time.Hour)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := addRemindBefore(tt.scheduledTime, tt.remindBefore)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestBuildReminderEmailContent(t *testing.T) {
	start := time.Date(2026, 6, 24, 20, 14, 0, 0, time.Local)
	subject, body := buildReminderEmailContent(
		"项漫漫", "宣讲会", "字节跳动2026校园招聘技术专场",
		start, "南湖校区 · 图书馆报告厅A301", "1h",
	)

	assert.Contains(t, subject, "就业中心校招信息平台")
	assert.Contains(t, subject, "宣讲会日程提醒")
	assert.Contains(t, body, "项漫漫 同学，您好")
	assert.Contains(t, body, "2026年06月24日 20:14")
	assert.Contains(t, body, "南湖校区 · 图书馆报告厅A301")
	assert.Contains(t, body, "活动开始前 1 小时")
	assert.Contains(t, body, "此致")
}
