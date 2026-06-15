package service

import (
	"testing"
	"time"

	"github.com/employment-center/campus-recruitment/internal/model"
	"github.com/stretchr/testify/assert"
)

func TestTextMatch(t *testing.T) {
	tests := []struct {
		name      string
		haystack  string
		needle    string
		wantMatch bool
	}{
		{"exact match", "Java开发", "Java开发", true},
		{"case insensitive", "JAVA开发", "java开发", true},
		{"haystack contains needle", "Java开发工程师", "Java", true},
		{"needle contains haystack", "Java", "Java开发工程师", true},
		{"no match", "产品经理", "Java开发", false},
		{"empty haystack", "", "Java", false},
		{"empty needle", "Java", "", false},
		{"both empty", "", "", false},
		{"whitespace trim", "  后端开发  ", "后端开发", true},
		{"partial match with spaces", "高级前端开发工程师", "前端开发", true},
		{"english match", "Backend Developer", "Backend", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.wantMatch, textMatch(tt.haystack, tt.needle))
		})
	}
}

func TestScoreCareerTalk(t *testing.T) {
	makeTalk := func(company, title, location string, positions, targetMajors []string) model.CareerTalk {
		return model.CareerTalk{
			Company:      company,
			Title:        title,
			Location:     location,
			Positions:    positions,
			TargetMajors: targetMajors,
			StartTime:    time.Now().Add(24 * time.Hour),
		}
	}

	tests := []struct {
		name        string
		talk        model.CareerTalk
		mc          *matchContext
		wantMinScore int
		wantReasons int // 至少有这么多条原因
	}{
		{
			name: "match position",
			talk: makeTalk("字节跳动", "前端开发专场", "北京", []string{"前端开发"}, nil),
			mc:   &matchContext{targetPositions: []string{"前端开发"}},
			wantMinScore: 20, wantReasons: 1,
		},
		{
			name: "match focus company",
			talk: makeTalk("华为", "技术交流会", "深圳", nil, nil),
			mc:   &matchContext{focusCompanies: []string{"华为"}},
			wantMinScore: 30, wantReasons: 1,
		},
		{
			name: "match preferred company",
			talk: makeTalk("腾讯", "开放日", "深圳", nil, nil),
			mc:   &matchContext{preferredCompanies: []string{"腾讯"}},
			wantMinScore: 15, wantReasons: 1,
		},
		{
			name: "match preferred city",
			talk: makeTalk("某公司", "测试活动", "武汉", nil, nil),
			mc:   &matchContext{preferredCities: []string{"武汉"}},
			wantMinScore: 10, wantReasons: 1,
		},
		{
			name: "match major",
			talk: makeTalk("某公司", "测试", "北京", nil, []string{"计算机科学与技术"}),
			mc:   &matchContext{major: "计算机科学与技术"},
			wantMinScore: 25, wantReasons: 1,
		},
		{
			name: "match college in title",
			talk: makeTalk("某公司", "计算机学院专场", "北京", nil, nil),
			mc:   &matchContext{college: "计算机学院"},
			wantMinScore: 5, wantReasons: 1,
		},
		{
			name: "multi match",
			talk: makeTalk("华为", "Java开发专场", "深圳",
				[]string{"Java开发", "后端开发"},
				[]string{"计算机科学与技术"}),
			mc: &matchContext{
				targetPositions:    []string{"Java开发"},
				focusCompanies:     []string{"华为"},
				preferredCities:    []string{"深圳"},
				major:              "计算机科学与技术",
			},
			wantMinScore: 85, wantReasons: 4,
		},
		{
			name: "no match",
			talk: makeTalk("未知公司", "未知活动", "未知城市", nil, nil),
			mc:   &matchContext{},
			wantMinScore: 0, wantReasons: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score, reasons := scoreCareerTalk(&tt.talk, tt.mc)
			assert.GreaterOrEqual(t, score, tt.wantMinScore)
			assert.GreaterOrEqual(t, len(reasons), tt.wantReasons)
		})
	}
}

func TestScoreJobFair(t *testing.T) {
	makeFair := func(title, location, targetAudience string, targetMajors []string) model.JobFair {
		return model.JobFair{
			Title:          title,
			Location:       location,
			TargetAudience: targetAudience,
			TargetMajors:   targetMajors,
			StartDate:      time.Now().Add(48 * time.Hour),
		}
	}

	tests := []struct {
		name        string
		fair        model.JobFair
		mc          *matchContext
		wantMinScore int
		wantReasons int
	}{
		{
			name: "match major",
			fair: makeFair("大型双选会", "武汉", "全体学生", []string{"软件工程"}),
			mc:   &matchContext{major: "软件工程"},
			wantMinScore: 25, wantReasons: 1,
		},
		{
			name: "match preferred city",
			fair: makeFair("武汉招聘会", "武汉", "", nil),
			mc:   &matchContext{preferredCities: []string{"武汉"}},
			wantMinScore: 10, wantReasons: 1,
		},
		{
			name: "match college in audience",
			fair: makeFair("专场招聘", "北京", "面向计算机学院", nil),
			mc:   &matchContext{college: "计算机学院"},
			wantMinScore: 15, wantReasons: 1,
		},
		{
			name: "match position in audience",
			fair: makeFair("IT专场", "上海", "Java开发、前端开发", nil),
			mc:   &matchContext{targetPositions: []string{"Java开发"}},
			wantMinScore: 15, wantReasons: 1,
		},
		{
			name: "match preferred company in title",
			fair: makeFair("华为技术专场", "深圳", "", nil),
			mc:   &matchContext{preferredCompanies: []string{"华为"}},
			wantMinScore: 10, wantReasons: 1,
		},
		{
			name: "no match",
			fair: makeFair("普通活动", "远方", "", nil),
			mc:   &matchContext{},
			wantMinScore: 0, wantReasons: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score, reasons := scoreJobFair(&tt.fair, tt.mc)
			assert.GreaterOrEqual(t, score, tt.wantMinScore)
			assert.GreaterOrEqual(t, len(reasons), tt.wantReasons)
		})
	}
}

func TestUniqueNonEmpty(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  []string
	}{
		{"empty", nil, []string{}},
		{"empty slice", []string{}, []string{}},
		{"single", []string{"a"}, []string{"a"}},
		{"dedup", []string{"a", "b", "a"}, []string{"a", "b"}},
		{"trim and dedup", []string{" a ", "a", "b"}, []string{"a", "b"}},
		{"filter empty", []string{"", "a", ""}, []string{"a"}},
		{"all empty", []string{"", "", ""}, []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, uniqueNonEmpty(tt.input))
		})
	}
}

func TestIndustryLabel(t *testing.T) {
	tests := []struct {
		name string
		code string
		want string
	}{
		{"internet → 互联网", "internet", "互联网"},
		{"finance → 金融", "finance", "金融"},
		{"manufacturing → 制造", "manufacturing", "制造"},
		{"consulting → 咨询", "consulting", "咨询"},
		{"unknown returns original", "unknown", "unknown"},
		{"empty returns empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, industryLabel(tt.code))
		})
	}
}
