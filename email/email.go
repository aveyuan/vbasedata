package email

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/wneessen/go-mail"
)

const defaultTimeout = 10 * time.Second

type Config struct {
	Username string `yaml:"username" json:"username"`
	Password string `yaml:"password" json:"password"`
	Host     string `yaml:"host" json:"host"`
	Port     string `yaml:"port" json:"port"`
	From     string `yaml:"from" json:"from"`
	Form     string `yaml:"form" json:"form"`       // 兼容旧配置拼写，From 优先
	Tls      bool   `yaml:"tls" json:"tls"`
	Timeout  int    `yaml:"timeout" json:"timeout"` // SMTP 发送超时，单位秒，默认 10
}

func (c *Config) fromAddress() string {
	if from := strings.TrimSpace(c.From); from != "" {
		return from
	}
	return strings.TrimSpace(c.Form)
}

func (c *Config) sendTimeout() time.Duration {
	if c.Timeout > 0 {
		return time.Duration(c.Timeout) * time.Second
	}
	return defaultTimeout
}

type BodyType string

const (
	TextBodyType BodyType = "text"
	HtmlBodyType BodyType = "html"
)

type Email struct {
	c    *Config
	slog *slog.Logger
}

func New(c *Config, log *slog.Logger) *Email {
	if log == nil {
		log = slog.Default()
	}
	var cfgCopy *Config
	if c != nil {
		copied := *c
		cfgCopy = &copied
	}
	return &Email{
		c:    cfgCopy,
		slog: log,
	}
}

type Msg struct {
	Title    string
	Body     string
	To       string
	ToList   []string
	Cc       []string
	Bcc      []string
	BodyType BodyType // TextBodyType 或 HtmlBodyType，默认按纯文本发送
}

func (m *Msg) recipients() []string {
	var list []string
	if to := strings.TrimSpace(m.To); to != "" {
		list = append(list, to)
	}
	for _, addr := range m.ToList {
		if trimmed := strings.TrimSpace(addr); trimmed != "" {
			list = append(list, trimmed)
		}
	}
	return list
}

func (t *Email) SendMsg(msg *Msg) error {
	return t.SendMsgContext(context.Background(), msg)
}

func (t *Email) SendMsgContext(ctx context.Context, msg *Msg) error {
	if t == nil || t.c == nil {
		return errors.New("邮件配置不能为空")
	}
	if msg == nil {
		return errors.New("邮件内容不能为空")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	host := strings.TrimSpace(t.c.Host)
	if host == "" {
		return errors.New("SMTP 主机不能为空")
	}
	log := t.slog
	if log == nil {
		log = slog.Default()
	}

	// 每次发送都新建 Msg，避免复用同一实例导致收件人累加、并发不安全。
	e := mail.NewMsg()
	if err := e.From(t.c.fromAddress()); err != nil {
		log.Error("failed to set From address", "error", err)
		return err
	}
	recipients := msg.recipients()
	if len(recipients) == 0 {
		return errors.New("收件人不能为空")
	}
	if err := e.To(recipients...); err != nil {
		log.Error("failed to set To address", "error", err)
		return err
	}
	if len(msg.Cc) > 0 {
		if err := e.Cc(msg.Cc...); err != nil {
			log.Error("failed to set Cc address", "error", err)
			return err
		}
	}
	if len(msg.Bcc) > 0 {
		if err := e.Bcc(msg.Bcc...); err != nil {
			log.Error("failed to set Bcc address", "error", err)
			return err
		}
	}

	txt := mail.TypeTextPlain
	if msg.BodyType == HtmlBodyType {
		txt = mail.TypeTextHTML
	}
	e.Subject(msg.Title)
	e.SetBodyString(txt, msg.Body)

	opts := []mail.Option{
		mail.WithSMTPAuth(mail.SMTPAuthAutoDiscover),
		mail.WithUsername(t.c.Username),
		mail.WithPassword(t.c.Password),
		mail.WithTimeout(t.c.sendTimeout()),
	}
	// go-mail 的 NewClient 第一个参数只接受主机名，端口需通过 WithPort 单独设置。
	if portStr := strings.TrimSpace(t.c.Port); portStr != "" {
		port, perr := strconv.Atoi(portStr)
		if perr != nil || port <= 0 || port > 65535 {
			return fmt.Errorf("无效的 SMTP 端口: %q", t.c.Port)
		}
		opts = append(opts, mail.WithPort(port))
	}
	if t.c.Tls {
		opts = append(opts, mail.WithSSL())
	}
	client, err := mail.NewClient(host, opts...)
	if err != nil {
		log.Error("failed to create mail client", "error", err)
		return err
	}
	if err := client.DialAndSendWithContext(ctx, e); err != nil {
		log.Error("failed to send mail", "error", err)
		return err
	}

	return nil
}
