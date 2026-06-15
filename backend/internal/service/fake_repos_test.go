package service

import (
	"context"
	"time"

	"github.com/employment-center/campus-recruitment/internal/dto/request"
	"github.com/employment-center/campus-recruitment/internal/model"
	"github.com/employment-center/campus-recruitment/internal/repository"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ========== fakeCareerTalkRepo ==========
type fakeCareerTalkRepo struct {
	talks map[uint64]*model.CareerTalk
}

func (f *fakeCareerTalkRepo) ListPublished(ctx context.Context, q *request.CareerTalkQuery, page, pageSize int) ([]model.CareerTalk, int64, error) {
	var list []model.CareerTalk
	for _, t := range f.talks {
		list = append(list, *t)
	}
	return list, int64(len(list)), nil
}
func (f *fakeCareerTalkRepo) FindPublishedByID(ctx context.Context, id uint64) (*model.CareerTalk, error) {
	if t, ok := f.talks[id]; ok {
		return t, nil
	}
	return nil, gorm.ErrRecordNotFound
}
func (f *fakeCareerTalkRepo) ListUpcomingWithin24h(ctx context.Context, limit int) ([]model.CareerTalk, error) {
	return nil, nil
}
func (f *fakeCareerTalkRepo) ListHotCompanies(ctx context.Context, limit int) ([]repository.HotCompany, error) {
	return nil, nil
}
func (f *fakeCareerTalkRepo) ListAdmin(ctx context.Context, q *request.AdminCareerTalkQuery, page, pageSize int) ([]model.CareerTalk, int64, error) {
	var list []model.CareerTalk
	for _, t := range f.talks {
		list = append(list, *t)
	}
	return list, int64(len(list)), nil
}
func (f *fakeCareerTalkRepo) FindByID(ctx context.Context, id uint64) (*model.CareerTalk, error) {
	if t, ok := f.talks[id]; ok {
		return t, nil
	}
	return nil, gorm.ErrRecordNotFound
}
func (f *fakeCareerTalkRepo) Create(ctx context.Context, talk *model.CareerTalk) error {
	if talk.ID == 0 {
		talk.ID = uint64(len(f.talks) + 1)
	}
	f.talks[talk.ID] = talk
	return nil
}
func (f *fakeCareerTalkRepo) Update(ctx context.Context, talk *model.CareerTalk) error {
	f.talks[talk.ID] = talk
	return nil
}
func (f *fakeCareerTalkRepo) SoftDelete(ctx context.Context, id uint64, updatedBy uint64) error {
	delete(f.talks, id)
	return nil
}
func (f *fakeCareerTalkRepo) BatchUpdateStatus(ctx context.Context, ids []uint64, status model.PublishStatus, updatedBy uint64) error {
	for _, id := range ids {
		if t, ok := f.talks[id]; ok {
			t.PublishStatus = status
		}
	}
	return nil
}
func (f *fakeCareerTalkRepo) RefreshSyncedAt(ctx context.Context, sourceType string) (int64, error) {
	return int64(len(f.talks)), nil
}

// ========== fakeJobFairRepo ==========
type fakeJobFairRepo struct {
	fairs map[uint64]*model.JobFair
}

func (f *fakeJobFairRepo) ListPublished(ctx context.Context, q *request.JobFairQuery, page, pageSize int) ([]model.JobFair, int64, error) {
	var list []model.JobFair
	for _, j := range f.fairs {
		list = append(list, *j)
	}
	return list, int64(len(list)), nil
}
func (f *fakeJobFairRepo) FindPublishedByID(ctx context.Context, id uint64) (*model.JobFair, error) {
	if j, ok := f.fairs[id]; ok {
		return j, nil
	}
	return nil, gorm.ErrRecordNotFound
}
func (f *fakeJobFairRepo) ListAdmin(ctx context.Context, q *request.AdminJobFairQuery, page, pageSize int) ([]model.JobFair, int64, error) {
	var list []model.JobFair
	for _, j := range f.fairs {
		list = append(list, *j)
	}
	return list, int64(len(list)), nil
}
func (f *fakeJobFairRepo) FindByID(ctx context.Context, id uint64) (*model.JobFair, error) {
	if j, ok := f.fairs[id]; ok {
		return j, nil
	}
	return nil, gorm.ErrRecordNotFound
}
func (f *fakeJobFairRepo) Create(ctx context.Context, fair *model.JobFair) error {
	if fair.ID == 0 {
		fair.ID = uint64(len(f.fairs) + 100)
	}
	f.fairs[fair.ID] = fair
	return nil
}
func (f *fakeJobFairRepo) Update(ctx context.Context, fair *model.JobFair) error {
	f.fairs[fair.ID] = fair
	return nil
}
func (f *fakeJobFairRepo) SoftDelete(ctx context.Context, id uint64, updatedBy uint64) error {
	delete(f.fairs, id)
	return nil
}
func (f *fakeJobFairRepo) BatchUpdateStatus(ctx context.Context, ids []uint64, status model.PublishStatus, updatedBy uint64) error {
	return nil
}
func (f *fakeJobFairRepo) RefreshSyncedAt(ctx context.Context, sourceType string) (int64, error) {
	return int64(len(f.fairs)), nil
}

// ========== fakeCalendarRepo ==========
type fakeCalendarRepo struct {
	events map[uint64]*model.CalendarEvent
	byUser map[uint64][]*model.CalendarEvent
	nextID uint64
}

func newFakeCalendarRepo() *fakeCalendarRepo {
	return &fakeCalendarRepo{
		events: make(map[uint64]*model.CalendarEvent),
		byUser: make(map[uint64][]*model.CalendarEvent),
		nextID: 1,
	}
}
func (f *fakeCalendarRepo) ListByUser(ctx context.Context, userID uint64, startDate, endDate, eventType string) ([]model.CalendarEvent, error) {
	var list []model.CalendarEvent
	for _, e := range f.events {
		if e.UserID == userID {
			list = append(list, *e)
		}
	}
	return list, nil
}
func (f *fakeCalendarRepo) FindByID(ctx context.Context, userID, id uint64) (*model.CalendarEvent, error) {
	if e, ok := f.events[id]; ok && e.UserID == userID {
		return e, nil
	}
	return nil, gorm.ErrRecordNotFound
}
func (f *fakeCalendarRepo) ExistsByUserEvent(ctx context.Context, userID, refID uint64, eventType string) (bool, error) {
	for _, e := range f.events {
		if e.UserID == userID && e.RefID == refID && string(e.EventType) == eventType {
			return true, nil
		}
	}
	return false, nil
}
func (f *fakeCalendarRepo) Create(ctx context.Context, event *model.CalendarEvent) error {
	event.ID = f.nextID
	f.nextID++
	f.events[event.ID] = event
	return nil
}
func (f *fakeCalendarRepo) Update(ctx context.Context, userID, id uint64, note string, remindBefore model.JSONStrings) error {
	if e, ok := f.events[id]; ok && e.UserID == userID {
		e.CustomNote = note
		e.RemindBefore = remindBefore
		return nil
	}
	return gorm.ErrRecordNotFound
}
func (f *fakeCalendarRepo) Delete(ctx context.Context, userID, id uint64) error {
	if e, ok := f.events[id]; ok && e.UserID == userID {
		delete(f.events, id)
		return nil
	}
	return gorm.ErrRecordNotFound
}
func (f *fakeCalendarRepo) ListUserRefSet(ctx context.Context, userID uint64) (map[string]map[uint64]bool, error) {
	set := make(map[string]map[uint64]bool)
	for _, e := range f.events {
		if e.UserID != userID {
			continue
		}
		key := string(e.EventType)
		if set[key] == nil {
			set[key] = make(map[uint64]bool)
		}
		set[key][e.RefID] = true
	}
	return set, nil
}

// ========== fakePreferenceRepo ==========
type fakePreferenceRepo struct {
	prefs map[uint64]*model.UserPreference
}

func (f *fakePreferenceRepo) FindByUserID(ctx context.Context, userID uint64) (*model.UserPreference, error) {
	if p, ok := f.prefs[userID]; ok {
		return p, nil
	}
	return nil, gorm.ErrRecordNotFound
}
func (f *fakePreferenceRepo) Upsert(ctx context.Context, pref *model.UserPreference) error {
	if _, ok := f.prefs[pref.UserID]; ok {
		pref.UpdatedAt = time.Now()
	}
	f.prefs[pref.UserID] = pref
	return nil
}

// ========== fakeAuditLogRepo ==========
type fakeAuditLogRepo struct{}

func (f *fakeAuditLogRepo) Create(ctx context.Context, log *model.AuditLog) error { return nil }
func (f *fakeAuditLogRepo) List(ctx context.Context, q *request.AuditLogQuery, page, pageSize int) ([]model.AuditLog, int64, error) {
	return nil, 0, nil
}

// ========== fakeSyncLogRepo ==========
type fakeSyncLogRepo struct {
	logs []model.SyncLog
}

func (f *fakeSyncLogRepo) Create(ctx context.Context, log *model.SyncLog) error {
	f.logs = append(f.logs, *log)
	return nil
}
func (f *fakeSyncLogRepo) Update(ctx context.Context, log *model.SyncLog) error {
	for i := range f.logs {
		if f.logs[i].TaskID == log.TaskID {
			f.logs[i] = *log
			return nil
		}
	}
	return nil
}
func (f *fakeSyncLogRepo) List(ctx context.Context, page, pageSize int) ([]model.SyncLog, int64, error) {
	return f.logs, int64(len(f.logs)), nil
}

// ========== fakeReminderService ==========
type fakeReminderService struct {
	generated []*model.CalendarEvent
}

func (f *fakeReminderService) ListLogs(ctx context.Context, userID uint64, c *gin.Context) (interface{}, int64, int, int, error) {
	return nil, 0, 1, 10, nil
}
func (f *fakeReminderService) GenerateReminders(ctx context.Context, event *model.CalendarEvent) error {
	f.generated = append(f.generated, event)
	return nil
}
func (f *fakeReminderService) ProcessPending(ctx context.Context) (int, error) {
	return 0, nil
}
func (f *fakeReminderService) CancelByCalendarEvent(ctx context.Context, calendarEventID uint64) error {
	return nil
}
