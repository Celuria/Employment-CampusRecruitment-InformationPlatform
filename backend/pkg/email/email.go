package email

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strings"

	"github.com/employment-center/campus-recruitment/config"
)

// Sender 邮件发送器
type Sender struct {
	cfg    config.EmailConfig
	tlsCfg *tls.Config
}

// NewSender 创建邮件发送器
func NewSender(cfg config.EmailConfig) *Sender {
	return &Sender{
		cfg: cfg,
		tlsCfg: &tls.Config{
			ServerName:         cfg.SMTPHost,
			InsecureSkipVerify: false,
		},
	}
}

// Enabled 返回邮件功能是否已启用
func (s *Sender) Enabled() bool {
	return s.cfg.Enabled
}

// Send 发送邮件。subject 为主题，body 为纯文本正文，to 为收件人列表
func (s *Sender) Send(to []string, subject, body string) error {
	if !s.cfg.Enabled {
		return fmt.Errorf("邮件功能未启用")
	}
	if len(to) == 0 {
		return fmt.Errorf("收件人为空")
	}

	from := s.cfg.Username
	fromName := s.cfg.FromName
	if fromName == "" {
		fromName = "就业中心"
	}

	msg := buildMessage(from, fromName, to, subject, body)
	addr := fmt.Sprintf("%s:%d", s.cfg.SMTPHost, s.cfg.SMTPPort)
	auth := smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.SMTPHost)

	// 465 为隐式 SSL（SMTPS），网易企业邮箱等常用此端口
	if s.cfg.SMTPPort == 465 {
		return s.sendWithImplicitTLS(addr, auth, from, to, []byte(msg))
	}

	// 587 / 25 等：使用标准库，自动协商 STARTTLS
	return smtp.SendMail(addr, auth, from, to, []byte(msg))
}

func (s *Sender) sendWithImplicitTLS(addr string, auth smtp.Auth, from string, to []string, msg []byte) error {
	conn, err := tls.Dial("tcp", addr, s.tlsCfg)
	if err != nil {
		return fmt.Errorf("smtp tls dial: %w", err)
	}
	defer conn.Close()

	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = s.cfg.SMTPHost
	}

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return fmt.Errorf("smtp new client: %w", err)
	}
	defer client.Close()

	if auth != nil {
		if ok, _ := client.Extension("AUTH"); ok {
			if err := client.Auth(auth); err != nil {
				return fmt.Errorf("smtp auth: %w", err)
			}
		}
	}

	if err := client.Mail(from); err != nil {
		return fmt.Errorf("smtp mail from: %w", err)
	}
	for _, rcpt := range to {
		if err := client.Rcpt(rcpt); err != nil {
			return fmt.Errorf("smtp rcpt to %s: %w", rcpt, err)
		}
	}

	wc, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp data: %w", err)
	}
	if _, err := wc.Write(msg); err != nil {
		return fmt.Errorf("smtp write: %w", err)
	}
	if err := wc.Close(); err != nil {
		return fmt.Errorf("smtp data close: %w", err)
	}
	return client.Quit()
}

func buildMessage(from, fromName string, to []string, subject, body string) string {
	sb := &strings.Builder{}
	sb.WriteString("From: ")
	if fromName != "" {
		sb.WriteString(fmt.Sprintf("%s <%s>", fromName, from))
	} else {
		sb.WriteString(from)
	}
	sb.WriteString("\r\n")
	sb.WriteString("To: ")
	sb.WriteString(strings.Join(to, ", "))
	sb.WriteString("\r\n")
	sb.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	sb.WriteString("MIME-Version: 1.0\r\n")
	sb.WriteString("Content-Type: text/plain; charset=\"UTF-8\"\r\n")
	sb.WriteString("Content-Transfer-Encoding: 8bit\r\n")
	sb.WriteString("\r\n")
	sb.WriteString(body)
	return sb.String()
}
