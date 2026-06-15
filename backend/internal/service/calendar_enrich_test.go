package service

import (
	"testing"

	"github.com/employment-center/campus-recruitment/internal/model"
	"github.com/stretchr/testify/assert"
)

func TestIsInUserCalendar(t *testing.T) {
	set := map[string]map[uint64]bool{
		"career_talk": {1: true, 2: true},
		"job_fair":    {10: true},
	}

	tests := []struct {
		name      string
		set       map[string]map[uint64]bool
		eventType string
		refID     uint64
		want      bool
	}{
		{"in set career_talk", set, "career_talk", 1, true},
		{"in set job_fair", set, "job_fair", 10, true},
		{"not in set refID", set, "career_talk", 999, false},
		{"not in set eventType", set, "unknown", 1, false},
		{"nil set", nil, "career_talk", 1, false},
		{"empty set", map[string]map[uint64]bool{}, "career_talk", 1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, isInUserCalendar(tt.set, tt.eventType, tt.refID))
		})
	}
}

func TestEnrichCareerTalksInCalendar(t *testing.T) {
	set := map[string]map[uint64]bool{
		"career_talk": {1: true},
	}

	list := []model.CareerTalk{
		{ID: 1, Title: "在日历中"},
		{ID: 2, Title: "不在日历中"},
		{ID: 3, Title: "也不在"},
	}

	result := enrichCareerTalksInCalendar(list, set)
	assert.True(t, result[0].InCalendar)
	assert.False(t, result[1].InCalendar)
	assert.False(t, result[2].InCalendar)

	// nil set returns list unchanged
	list2 := []model.CareerTalk{{ID: 1}, {ID: 2}}
	result2 := enrichCareerTalksInCalendar(list2, nil)
	assert.False(t, result2[0].InCalendar)
	assert.False(t, result2[1].InCalendar)
}

func TestEnrichCareerTalkInCalendar(t *testing.T) {
	set := map[string]map[uint64]bool{"career_talk": {5: true}}

	talk := &model.CareerTalk{ID: 5}
	enrichCareerTalkInCalendar(talk, set)
	assert.True(t, talk.InCalendar)

	// nil talk
	enrichCareerTalkInCalendar(nil, set)

	// nil set
	talk2 := &model.CareerTalk{ID: 5}
	enrichCareerTalkInCalendar(talk2, nil)
	assert.False(t, talk2.InCalendar)
}

func TestEnrichJobFairsInCalendar(t *testing.T) {
	set := map[string]map[uint64]bool{"job_fair": {100: true}}

	list := []model.JobFair{
		{ID: 100, Title: "在日历中"},
		{ID: 200, Title: "不在"},
	}

	result := enrichJobFairsInCalendar(list, set)
	assert.True(t, result[0].InCalendar)
	assert.False(t, result[1].InCalendar)

	// nil set returns unchanged
	list2 := []model.JobFair{{ID: 100}, {ID: 200}}
	result2 := enrichJobFairsInCalendar(list2, nil)
	assert.False(t, result2[0].InCalendar)
}

func TestEnrichJobFairInCalendar(t *testing.T) {
	set := map[string]map[uint64]bool{"job_fair": {50: true}}

	fair := &model.JobFair{ID: 50}
	enrichJobFairInCalendar(fair, set)
	assert.True(t, fair.InCalendar)

	fair2 := &model.JobFair{ID: 99}
	enrichJobFairInCalendar(fair2, set)
	assert.False(t, fair2.InCalendar)

	// nil arguments
	enrichJobFairInCalendar(nil, set)
	enrichJobFairInCalendar(fair, nil)
}
