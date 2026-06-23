package service

import (
	"context"
	"fmt"
	"time"

	"github.com/employment-center/campus-recruitment/internal/model"
	"github.com/employment-center/campus-recruitment/internal/repository"
	"github.com/employment-center/campus-recruitment/pkg/apperrors"
	"github.com/employment-center/campus-recruitment/pkg/email"
	"github.com/employment-center/campus-recruitment/pkg/logger"
	"github.com/employment-center/campus-recruitment/pkg/pagination"
	"github.com/gin-gonic/gin"
)

type reminderServiceImpl struct {
	repo        repository.ReminderRepository
	userRepo    repository.UserRepository
	emailSender *email.Sender
}

func NewReminderService(
	repo repository.ReminderRepository,
	userRepo repository.UserRepository,
	emailSender *email.Sender,
) ReminderService {
	return &reminderServiceImpl{
		repo:        repo,
		userRepo:    userRepo,
		emailSender: emailSender,
	}
}

// ListLogs 查询用户的提醒记录（分页）
func (s *reminderServiceImpl) ListLogs(ctx context.Context, userID uint64, c *gin.Context) (interface{}, int64, int, int, error) {
	page := pagination.ParsePage(c.Query("page"))
	pageSize := pagination.ParsePageSize(c.Query("pageSize"))
	list, total, err := s.repo.ListByUser(ctx, userID, page, pageSize)
	if err != nil {
		return nil, 0, 0, 0, apperrors.ErrInternalServer
	}
	return list, total, page, pageSize, nil
}

// GenerateReminders 为日历事件生成提醒记录
// 根据 remindBefore 数组，为每个提醒时间创建一条 pending 记录
func (s *reminderServiceImpl) GenerateReminders(ctx context.Context, event *model.CalendarEvent) error {
	// 先清理该事件已有的 pending 提醒，避免重复
	if err := s.repo.DeleteByCalendarEvent(ctx, event.ID); err != nil {
		return err
	}

	if len(event.RemindBefore) == 0 {
		return nil
	}

	logs := make([]model.ReminderLog, 0, len(event.RemindBefore))
	for _, rb := range event.RemindBefore {
		scheduledTime := calculateScheduledTime(event.StartTime, rb)
		// 只生成未来的提醒
		if scheduledTime.Before(time.Now()) {
			continue
		}
		logs = append(logs, model.ReminderLog{
			CalendarEventID: event.ID,
			UserID:          event.UserID,
			EventTitle:      event.Title,
			EventLocation:   event.Location,
			EventType:       event.EventType,
			RemindBefore:    rb,
			ScheduledTime:   scheduledTime,
			Status:          model.ReminderPending,
		})
	}

	return s.repo.BatchCreate(ctx, logs)
}

// ProcessPending 处理所有到时间的待发送提醒
// 由定时调度器调用，标记已发送并发邮件通知用户
func (s *reminderServiceImpl) ProcessPending(ctx context.Context) (int, error) {
	now := time.Now()
	list, err := s.repo.FindPendingByScheduledTime(ctx, now, 100)
	if err != nil {
		return 0, err
	}

	processed := 0
	for _, rm := range list {
		if err := s.sendReminderEmail(ctx, rm); err != nil {
			sugar := logger.Log.Sugar()
			sugar.Errorf("reminder email failed: id=%d user=%d event=%s err=%v", rm.ID, rm.UserID, rm.EventTitle, err)
			_ = s.repo.MarkFailed(ctx, rm.ID, err.Error())
			continue
		}
		if err := s.repo.MarkSent(ctx, rm.ID, now); err != nil {
			_ = s.repo.MarkFailed(ctx, rm.ID, err.Error())
			continue
		}
		processed++
	}
	return processed, nil
}

// CancelByCalendarEvent 取消指定日历事件的所有待发送提醒
func (s *reminderServiceImpl) CancelByCalendarEvent(ctx context.Context, calendarEventID uint64) error {
	return s.repo.DeleteByCalendarEvent(ctx, calendarEventID)
}

// sendReminderEmail 向用户发送活动提醒邮件
func (s *reminderServiceImpl) sendReminderEmail(ctx context.Context, rm model.ReminderLog) error {
	if s.emailSender == nil || !s.emailSender.Enabled() {
		return fmt.Errorf("邮件功能未启用")
	}

	user, err := s.userRepo.FindByID(ctx, rm.UserID)
	if err != nil {
		return fmt.Errorf("查询用户失败: %w", err)
	}
	if user.Email == "" {
		return fmt.Errorf("用户未设置邮箱")
	}

	eventLabel := "宣讲会"
	if rm.EventType == model.EventTypeJobFair {
		eventLabel = "双选会"
	}

	eventStartTime := addRemindBefore(rm.ScheduledTime, rm.RemindBefore)
	name := user.Name
	if name == "" {
		name = user.Username
	}

	subject, body := buildReminderEmailContent(name, eventLabel, rm.EventTitle, eventStartTime, rm.EventLocation, rm.RemindBefore)

	if err := s.emailSender.Send([]string{user.Email}, subject, body); err != nil {
		return fmt.Errorf("发送至 %s 失败: %w", user.Email, err)
	}

	logger.Log.Sugar().Infof("reminder email: sent to %s, event=%s", user.Email, rm.EventTitle)
	return nil
}

const reminderPlatformName = "就业中心校招信息平台"

// buildReminderEmailContent 生成正式的活动提醒邮件主题与正文
func buildReminderEmailContent(
	recipientName, eventLabel, eventTitle string,
	eventStartTime time.Time,
	eventLocation, remindBefore string,
) (subject, body string) {
	timeStr := eventStartTime.Format("2006年01月02日 15:04")
	remindLabel := remindBeforeLabel(remindBefore)

	subject = fmt.Sprintf("【%s】%s日程提醒｜%s", reminderPlatformName, eventLabel, eventTitle)

	body = fmt.Sprintf(`%s 同学，您好：

%s 谨就您已纳入个人校招日历的下列活动，向您发送正式日程提醒。本次活动即将临近，敬请留意并提前做好相关准备。

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  活 动 信 息
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  活动名称：%s
  活动类型：校园%s
  举办时间：%s（北京时间）
  举办地点：%s
  提醒说明：本邮件于活动开始前 %s 自动发送
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

温馨提示：
  1. 请再次核对活动时间、地点及出行安排，以免耽误参会；
  2. 参加线下宣讲会或双选会，建议携带个人简历、成绩单等材料；
  3. 如需调整提醒时间或取消关注，请登录平台，在「个人中心 → 偏好设置」或「我的日历」中进行管理。

祝您求职顺利，前程似锦！

此致
敬礼

%s
（本邮件由系统自动发送，请勿直接回复；如有疑问，请联系所在学院就业指导教师或学校就业中心。）
`,
		recipientName,
		reminderPlatformName,
		eventTitle,
		eventLabel,
		timeStr,
		eventLocation,
		remindLabel,
		reminderPlatformName,
	)
	return subject, body
}

func remindBeforeLabel(remindBefore string) string {
	switch remindBefore {
	case "1h":
		return "1 小时"
	case "1d":
		return "1 天"
	case "3d":
		return "3 天"
	default:
		return "1 天"
	}
}

// calculateScheduledTime 根据 remindBefore 值计算提醒目标时间
func calculateScheduledTime(startTime time.Time, remindBefore string) time.Time {
	switch remindBefore {
	case "1h":
		return startTime.Add(-1 * time.Hour)
	case "1d":
		return startTime.Add(-24 * time.Hour)
	case "3d":
		return startTime.Add(-72 * time.Hour)
	default:
		return startTime.Add(-24 * time.Hour) // 默认提前一天
	}
}

// addRemindBefore 反推：提醒时间 + 提前量 = 活动开始时间
func addRemindBefore(scheduledTime time.Time, remindBefore string) time.Time {
	switch remindBefore {
	case "1h":
		return scheduledTime.Add(1 * time.Hour)
	case "1d":
		return scheduledTime.Add(24 * time.Hour)
	case "3d":
		return scheduledTime.Add(72 * time.Hour)
	default:
		return scheduledTime.Add(24 * time.Hour)
	}
}
