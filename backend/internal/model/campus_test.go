package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCampusLabel(t *testing.T) {
	tests := []struct {
		name   string
		campus string
		want   string
	}{
		{"nanhu → 南湖校区", CampusNanhu, "南湖校区"},
		{"mafangshan → 马房山校区", CampusMafangshan, "马房山校区"},
		{"yujiato → 余家头校区", CampusYujiato, "余家头校区"},
		{"online → 线上", CampusOnline, "线上"},
		{"unknown returns original", "unknown", "unknown"},
		{"empty returns empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, CampusLabel(tt.campus))
		})
	}
}

func TestFormatEventLocation(t *testing.T) {
	tests := []struct {
		name   string
		campus string
		venue  string
		want   string
	}{
		// 线上场景
		{"online with venue", CampusOnline, "腾讯会议", "线上 · 腾讯会议"},
		{"online no venue", CampusOnline, "", "线上"},
		{"online venue with spaces", CampusOnline, "  钉钉群  ", "线上 · 钉钉群"},

		// 正常校区 + 楼栋
		{"nanhu with venue", CampusNanhu, "博学楼A101", "南湖校区 · 博学楼A101"},
		{"mafangshan with venue", CampusMafangshan, "东院教1楼", "马房山校区 · 东院教1楼"},
		{"nanhu no venue", CampusNanhu, "", "南湖校区"},
		{"mafangshan no venue", CampusMafangshan, "", "马房山校区"},

		// 未知校区
		{"unknown campus with venue", "unknown_campus", "某栋楼", "某栋楼"},
		{"unknown campus no venue", "unknown_campus", "", "unknown_campus"},

		// 校区中文名 + venue
		{"chinese campus with venue", "南湖校区", "教学楼", "教学楼"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, FormatEventLocation(tt.campus, tt.venue))
		})
	}
}
