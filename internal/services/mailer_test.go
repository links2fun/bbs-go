package services

import (
	"bbs-go/internal/models/dto"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewMailSender_Validation(t *testing.T) {
	// SMTP 缺字段应报错
	if _, err := newMailSender(dto.SmtpConfig{Channel: "smtp", Host: "smtp.example.com"}); err == nil {
		t.Fatal("expected incomplete smtp config to fail")
	}
	// API 通道未知 provider 应报错
	if _, err := newMailSender(dto.SmtpConfig{Channel: "api", Provider: "aws-ses"}); err == nil {
		t.Fatal("expected unknown provider to fail")
	}
	// SendGrid 缺 apiKey / 发件人应报错
	if _, err := newMailSender(dto.SmtpConfig{Channel: "api", Provider: "sendgrid", FromEmail: "a@example.com"}); err == nil {
		t.Fatal("expected incomplete sendgrid config to fail")
	}
	// Mailgun 缺域名应报错
	if _, err := newMailSender(dto.SmtpConfig{Channel: "api", Provider: "mailgun", ApiKey: "key", FromEmail: "a@example.com"}); err == nil {
		t.Fatal("expected incomplete mailgun config to fail")
	}
	// 未知通道应报错
	if _, err := newMailSender(dto.SmtpConfig{Channel: "carrier-pigeon"}); err == nil {
		t.Fatal("expected unknown channel to fail")
	}
}

func TestSendgridSender(t *testing.T) {
	var auth string
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	cfg := dto.SmtpConfig{
		Channel:    "api",
		Provider:   "sendgrid",
		ApiUrl:     server.URL,
		ApiKey:     "sg-test-key",
		FromEmail:  "noreply@example.com",
		FromName:   "Demo",
	}
	sender, err := newMailSender(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := sender.Send("user@example.com", "Subject", "<p>hi</p>"); err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer sg-test-key" {
		t.Fatalf("unexpected authorization header: %s", auth)
	}
	from, _ := body["from"].(map[string]any)
	if from["email"] != "noreply@example.com" || from["name"] != "Demo" {
		t.Fatalf("unexpected from payload: %v", from)
	}
	pers, _ := body["personalizations"].([]any)
	pers0, _ := pers[0].(map[string]any)
	toArr, _ := pers0["to"].([]any)
	to0, _ := toArr[0].(map[string]any)
	if to0["email"] != "user@example.com" {
		t.Fatalf("unexpected to payload: %v", to0)
	}
	if body["subject"] != "Subject" {
		t.Fatalf("unexpected subject: %v", body["subject"])
	}
	content, _ := body["content"].([]any)
	content0, _ := content[0].(map[string]any)
	if content0["value"] != "<p>hi</p>" {
		t.Fatalf("unexpected content: %v", content0)
	}
}

func TestResendSender(t *testing.T) {
	var auth string
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := dto.SmtpConfig{
		Channel:    "api",
		Provider:   "resend",
		ApiUrl:     server.URL,
		ApiKey:     "re-test-key",
		FromEmail:  "noreply@example.com",
		FromName:   "Demo",
	}
	sender, _ := newMailSender(cfg)
	if err := sender.Send("user@example.com", "Subject", "<p>hi</p>"); err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer re-test-key" {
		t.Fatalf("unexpected authorization header: %s", auth)
	}
	if body["from"] != "Demo <noreply@example.com>" {
		t.Fatalf("unexpected from: %v", body["from"])
	}
	toArr, _ := body["to"].([]any)
	if toArr[0] != "user@example.com" {
		t.Fatalf("unexpected to: %v", toArr)
	}
}

func TestMailgunSender(t *testing.T) {
	var auth string
	var form map[string]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		_ = r.ParseForm()
		form = map[string]string{
			"from":    r.PostForm.Get("from"),
			"to":      r.PostForm.Get("to"),
			"subject": r.PostForm.Get("subject"),
			"html":    r.PostForm.Get("html"),
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := dto.SmtpConfig{
		Channel:        "api",
		Provider:       "mailgun",
		ApiUrl:         server.URL,
		ApiKey:         "mg-test-key",
		MailgunDomain:  "mg.example.com",
		FromEmail:      "noreply@example.com",
		FromName:       "Demo",
	}
	sender, _ := newMailSender(cfg)
	if err := sender.Send("user@example.com", "Subject", "<p>hi</p>"); err != nil {
		t.Fatal(err)
	}
	// Basic 认证：用户名固定 api，密码为 apiKey
	if !strings.HasPrefix(auth, "Basic ") {
		t.Fatalf("unexpected authorization: %s", auth)
	}
	if form["to"] != "user@example.com" || form["subject"] != "Subject" || form["html"] != "<p>hi</p>" {
		t.Fatalf("unexpected form: %v", form)
	}
	if form["from"] != "Demo <noreply@example.com>" {
		t.Fatalf("unexpected from: %v", form["from"])
	}
}

func TestAPISender_Non2xx(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("invalid api key"))
	}))
	defer server.Close()

	cfg := dto.SmtpConfig{
		Channel:   "api",
		Provider:  "sendgrid",
		ApiUrl:    server.URL,
		ApiKey:    "bad-key",
		FromEmail: "noreply@example.com",
	}
	sender, _ := newMailSender(cfg)
	err := sender.Send("user@example.com", "Subject", "<p>hi</p>")
	if err == nil || !strings.Contains(err.Error(), "401") || !strings.Contains(err.Error(), "invalid api key") {
		t.Fatalf("expected non-2xx error with status and body, got %v", err)
	}
}
