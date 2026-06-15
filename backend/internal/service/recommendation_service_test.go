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

func TestHasMatched(t *testing.T) {
	assert.True(t, (&recommendationService{}).hasMatched([]rankedRecommendation{{}}))
	assert.False(t, (&recommendationService{}).hasMatched(nil))
	assert.False(t, (&recommendationService{}).hasMatched([]rankedRecommendation{}))
}

func TestToCareerTalkVO(t *testing.T) {
	now := time.Now()
	future := now.Add(24 * time.Hour)
	past := now.Add(-24 * time.Hour)

	talk := model.CareerTalk{
		ID:           1,
		Title:        "测试宣讲会",
		Company:      "测试公司",
		IndustryCode: "internet",
		CompanySize:  "1000-9999人",
		Format:       model.FormatOffline,
		Positions:    model.JSONStrings{"Java开发", "前端开发"},
		StartTime:    future,
	}

	vo := toCareerTalkVO(&talk, now, 25, []string{"匹配原因1"})
	assert.Equal(t, uint64(1), vo.ID)
	assert.Equal(t, "career_talk", vo.EventType)
	assert.Equal(t, "测试宣讲会", vo.Title)
	assert.Equal(t, "测试公司", vo.Company)
	assert.Equal(t, "互联网", vo.Industry)
	assert.Equal(t, "internet", vo.IndustryCode)
	assert.Equal(t, "1000-9999人", vo.CompanySize)
	assert.Equal(t, string(model.FormatOffline), vo.Format)
	assert.Equal(t, []string{"Java开发", "前端开发"}, vo.Positions)
	assert.Equal(t, string(model.EventUpcoming), vo.Status)
	assert.Equal(t, 25, vo.MatchScore)
	assert.Equal(t, []string{"匹配原因1"}, vo.MatchReasons)
	assert.Equal(t, future.Format(time.RFC3339), vo.StartTime)

	// 已结束的
	vo2 := toCareerTalkVO(&model.CareerTalk{
		ID: 2, Title: "旧活动", StartTime: past, Format: model.FormatOnline, Positions: nil,
	}, now, 0, nil)
	assert.Equal(t, string(model.EventEnded), vo2.Status)
	assert.Equal(t, []string{}, vo2.MatchReasons)
}

func TestToJobFairVO(t *testing.T) {
	startDate := time.Date(2026, 6, 20, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2026, 6, 21, 0, 0, 0, 0, time.UTC)
	deadline := time.Date(2026, 6, 19, 12, 0, 0, 0, time.UTC)
	count := 50

	fair := model.JobFair{
		ID:             10,
		Title:          "大型双选会",
		StartDate:      startDate,
		EndDate:        &endDate,
		Location:       "体育馆",
		CompanyCount:   &count,
		TargetAudience: "全校学生",
		DetailURL:      "https://example.com",
		Deadline:       &deadline,
	}

	vo := toJobFairVO(&fair, 15, []string{"匹配专业"})
	assert.Equal(t, uint64(10), vo.ID)
	assert.Equal(t, "job_fair", vo.EventType)
	assert.Equal(t, "大型双选会", vo.Title)
	assert.Equal(t, "2026-06-20", vo.StartDate)
	assert.Equal(t, "2026-06-21", vo.EndDate)
	assert.Equal(t, startDate.Format(time.RFC3339), vo.StartTime)
	assert.Equal(t, "体育馆", vo.Location)
	assert.Equal(t, 50, *vo.CompanyCount)
	assert.Equal(t, "全校学生", vo.TargetAudience)
	assert.Equal(t, "https://example.com", vo.DetailURL)
	assert.Equal(t, 15, vo.MatchScore)
	assert.Equal(t, []string{"匹配专业"}, vo.MatchReasons)
	assert.Equal(t, deadline.Format(time.RFC3339), vo.Deadline)

	// 无 endDate 和 deadline
	fair2 := model.JobFair{ID: 11, Title: "简版", StartDate: startDate, Location: "线上"}
	vo2 := toJobFairVO(&fair2, 0, nil)
	assert.Equal(t, "", vo2.EndDate)
	assert.Equal(t, "", vo2.Deadline)
	assert.Equal(t, []string{}, vo2.MatchReasons)
}

func TestBuildFallbackList(t *testing.T) {
	svc := &recommendationService{}
	now := time.Now()

	talks := []model.CareerTalk{
		{ID: 1, Title: "宣讲A", Company: "公司A", StartTime: now.Add(2 * time.Hour), Format: model.FormatOnline},
		{ID: 2, Title: "宣讲B", Company: "公司B", StartTime: now.Add(1 * time.Hour), Format: model.FormatOffline},
	}
	fairs := []model.JobFair{
		{ID: 3, Title: "双选A", StartDate: now.Add(5 * time.Hour), Location: "校体育馆"},
	}

	result := svc.buildFallbackList(talks, fairs)
	assert.Len(t, result, 3)
	// 按时间排序：B(1h) → A(2h) → 双选A(5h)
	assert.Equal(t, "宣讲B", result[0].vo.Title)
	assert.Equal(t, "宣讲A", result[1].vo.Title)
	assert.Equal(t, "双选A", result[2].vo.Title)
	assert.Equal(t, 0, result[0].score)
	assert.Equal(t, 0, result[1].score)
}

func TestRankItems(t *testing.T) {
	svc := &recommendationService{}
	now := time.Now()

	talks := []model.CareerTalk{
		{
			ID: 1, Title: "Java专场", Company: "华为", Location: "深圳",
			Positions: model.JSONStrings{"Java开发", "后端开发"},
			StartTime: now.Add(24 * time.Hour), Format: model.FormatOffline,
		},
		{
			ID: 2, Title: "产品专场", Company: "腾讯", Location: "远程",
			Positions: model.JSONStrings{"产品经理"},
			StartTime: now.Add(48 * time.Hour), Format: model.FormatOnline,
		},
		{
			ID: 3, Title: "不匹配活动", Company: "未知", Location: "远方",
			Positions: model.JSONStrings{"测试"},
			StartTime: now.Add(72 * time.Hour), Format: model.FormatOnline,
		},
	}

	mc := &matchContext{
		targetPositions: []string{"Java开发"},
		focusCompanies:  []string{"华为"},
	}

	result := svc.rankItems(talks, nil, mc)
	assert.Len(t, result, 1) // 只有 Java专场 匹配
	assert.Equal(t, "Java专场", result[0].vo.Title)
	assert.Greater(t, result[0].score, 0)
	assert.Greater(t, len(result[0].vo.MatchReasons), 0)

	// 无匹配
	result2 := svc.rankItems([]model.CareerTalk{talks[2]}, nil, &matchContext{})
	assert.Empty(t, result2)
}
