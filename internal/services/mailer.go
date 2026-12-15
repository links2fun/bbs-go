package services

import (
	"bbs-go/internal/cache"
	"bbs-go/internal/models/constants"
	"bbs-go/internal/models/dto"
	"bytes"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/smtp"
	"net/url"
	"strings"
	"time"

	"github.com/jordan-wright/email"
)

const (
	mailChannelSMTP = "smtp"
	mailChannelAPI  = "api"

	mailProviderSendgrid = "sendgrid"
	mailProviderResend   = "resend"
	mailProviderMailgun  = "mailgun"
)

var mailHTTPClient = &http.Client{Timeout: 10 * time.Second}

// mailSender 抽象两种投递通道：SMTP 与第三方 HTTP API。
type mailSender interface {
	Send(to, subject, html string) error
}

func newMailSender(cfg dto.SmtpConfig) (mailSender, error) {
	channel := strings.TrimSpace(cfg.Channel)
	if channel == "" {
		channel = mailChannelSMTP
	}
	switch channel {
	case mailChannelSMTP:
		if err := validateSmtpConfig(cfg); err != nil {
			return nil, err
		}
		return &smtpSender{cfg: cfg}, nil
	case mailChannelAPI:
		if err := validateApiConfig(cfg); err != nil {
			return nil, err
		}
		return &apiSender{cfg: cfg}, nil
	default:
		return nil, fmt.Errorf("unsupported mail channel: %s", channel)
	}
}

func validateSmtpConfig(cfg dto.SmtpConfig) error {
	if strsIsBlank(cfg.Host) || strsIsBlank(cfg.Port) ||
		strsIsBlank(cfg.Username) || strsIsBlank(cfg.Password) {
		return errors.New("smtp config is incomplete")
	}
	return nil
}

func validateApiConfig(cfg dto.SmtpConfig) error {
	switch strings.TrimSpace(cfg.Provider) {
	case mailProviderSendgrid, mailProviderResend:
		if strsIsBlank(cfg.ApiKey) || strsIsBlank(cfg.FromEmail) {
			return errors.New("api mail config is incomplete")
		}
	case mailProviderMailgun:
		if strsIsBlank(cfg.ApiKey) || strsIsBlank(cfg.MailgunDomain) || strsIsBlank(cfg.FromEmail) {
			return errors.New("api mail config is incomplete")
		}
	default:
		return fmt.Errorf("unsupported mail provider: %s", cfg.Provider)
	}
	return nil
}

func strsIsBlank(s string) bool {
	return strings.TrimSpace(s) == ""
}

// senderDisplayName 优先取配置的发件人名称，为空时回退站点名。
func senderDisplayName(cfg dto.SmtpConfig) string {
	name := strings.TrimSpace(cfg.FromName)
	if name == "" {
		name = cache.SysConfigCache.GetStr(constants.SysConfigSiteTitle)
	}
	return strings.TrimSpace(name)
}

// fromAddress 拼接 “名称 <邮箱>”；名称为空时只返回邮箱。
func fromAddress(cfg dto.SmtpConfig) string {
	name := senderDisplayName(cfg)
	if name == "" {
		return cfg.FromEmail
	}
	return fmt.Sprintf("%s <%s>", name, cfg.FromEmail)
}

// ---------- SMTP ----------

type smtpSender struct {
	cfg dto.SmtpConfig
}

func (s *smtpSender) Send(to, subject, html string) error {
	return sendViaSMTP(s.cfg, to, subject, html)
}

func sendViaSMTP(cfg dto.SmtpConfig, to, subject, html string) error {
	addr := net.JoinHostPort(cfg.Host, cfg.Port)
	auth := smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host)
	tlsConfig := smtpTLSConfig(cfg.Host)

	e := email.NewEmail()
	e.From = cfg.Username
	e.To = []string{to}
	e.Subject = subject
	e.HTML = []byte(html)

	if cfg.SSL {
		return e.SendWithTLS(addr, auth, tlsConfig)
	}
	return e.Send(addr, auth)
}

func smtpTLSConfig(host string) *tls.Config {
	// Use the system trust store and verify the configured SMTP server's identity.
	return &tls.Config{ServerName: host}
}

// ---------- HTTP API ----------

type apiSender struct {
	cfg dto.SmtpConfig
}

func (s *apiSender) Send(to, subject, html string) error {
	switch strings.TrimSpace(s.cfg.Provider) {
	case mailProviderSendgrid:
		return s.sendSendgrid(to, subject, html)
	case mailProviderResend:
		return s.sendResend(to, subject, html)
	case mailProviderMailgun:
		return s.sendMailgun(to, subject, html)
	default:
		return fmt.Errorf("unsupported mail provider: %s", s.cfg.Provider)
	}
}

func (s *apiSender) sendSendgrid(to, subject, html string) error {
	endpoint := s.cfg.ApiUrl
	if strsIsBlank(endpoint) {
		endpoint = "https://api.sendgrid.com/v3/mail/send"
	}
	body := map[string]any{
		"from": map[string]any{
			"email": s.cfg.FromEmail,
			"name":  senderDisplayName(s.cfg),
		},
		"personalizations": []map[string]any{
			{"to": []map[string]any{{"email": to}}},
		},
		"subject": subject,
		"content": []map[string]any{
			{"type": "text/html", "value": html},
		},
	}
	return postJSON(endpoint, "Bearer "+s.cfg.ApiKey, body)
}

func (s *apiSender) sendResend(to, subject, html string) error {
	endpoint := s.cfg.ApiUrl
	if strsIsBlank(endpoint) {
		endpoint = "https://api.resend.com/emails"
	}
	body := map[string]any{
		"from":    fromAddress(s.cfg),
		"to":      []string{to},
		"subject": subject,
		"html":    html,
	}
	return postJSON(endpoint, "Bearer "+s.cfg.ApiKey, body)
}

func (s *apiSender) sendMailgun(to, subject, html string) error {
	endpoint := s.cfg.ApiUrl
	if strsIsBlank(endpoint) {
		endpoint = fmt.Sprintf("https://api.mailgun.net/v3/%s/messages", s.cfg.MailgunDomain)
	}
	form := url.Values{}
	form.Set("from", fromAddress(s.cfg))
	form.Set("to", to)
	form.Set("subject", subject)
	form.Set("html", html)

	req, err := http.NewRequest(http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth("api", s.cfg.ApiKey)

	resp, err := mailHTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return checkAPIResponse(resp)
}

func postJSON(endpoint, authHeader string, body any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if !strsIsBlank(authHeader) {
		req.Header.Set("Authorization", authHeader)
	}
	resp, err := mailHTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return checkAPIResponse(resp)
}

func checkAPIResponse(resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
	detail := strings.TrimSpace(string(respBody))
	return fmt.Errorf("mail api responded %d: %s", resp.StatusCode, detail)
}
