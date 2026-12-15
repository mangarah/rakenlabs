package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"net/smtp"
	"net/url"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidOTP         = errors.New("kode OTP tidak valid atau kedaluwarsa")
	ErrRateLimited        = errors.New("terlalu banyak permintaan, coba lagi nanti")
	ErrCaptcha            = errors.New("verifikasi anti-bot gagal")
	ErrOAuthNotConfigured = errors.New("login Google belum dikonfigurasi")
	ErrInvalidOAuth       = errors.New("kredensial Google tidak valid")
	ErrOTPUnavailable     = errors.New("penyimpanan OTP tidak tersedia")
)

var authHTTP = &http.Client{Timeout: 10 * time.Second}

const otpTTL = 10 * time.Minute

func (s *Service) VerifyCaptcha(ctx context.Context, token string) error {
	if s.ext.TurnstileSecret == "" {
		return nil
	}
	if strings.TrimSpace(token) == "" {
		return ErrCaptcha
	}
	form := url.Values{
		"secret":   {s.ext.TurnstileSecret},
		"response": {token},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://challenges.cloudflare.com/turnstile/v0/siteverify",
		strings.NewReader(form.Encode()))
	if err != nil {
		return ErrCaptcha
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := authHTTP.Do(req)
	if err != nil {
		return ErrCaptcha
	}
	defer res.Body.Close()
	var out struct {
		Success bool `json:"success"`
	}
	if json.NewDecoder(res.Body).Decode(&out) != nil || !out.Success {
		return ErrCaptcha
	}
	return nil
}

// RequestOTP creates a 6-digit code, stores its hash in Redis and sends it by
// SMTP. Without SMTP configured the code is written to the server log.
func (s *Service) RequestOTP(ctx context.Context, email, captchaToken string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if !validEmail(email) {
		return fmt.Errorf("%w: email tidak valid", ErrValidation)
	}
	if err := s.VerifyCaptcha(ctx, captchaToken); err != nil {
		return err
	}
	if s.rdb == nil {
		return ErrOTPUnavailable
	}
	rlKey := "otp:rl:" + email
	count, err := s.rdb.Incr(ctx, rlKey).Result()
	if err != nil {
		return ErrOTPUnavailable
	}
	if count == 1 {
		s.rdb.Expire(ctx, rlKey, 10*time.Minute)
	}
	if count > 5 {
		return ErrRateLimited
	}
	code, err := sixDigitCode()
	if err != nil {
		return err
	}
	if err := s.rdb.Set(ctx, "otp:"+email, otpHash(email, code, s.secret), otpTTL).Err(); err != nil {
		return ErrOTPUnavailable
	}
	if err := s.sendOTP(email, code); err != nil {
		return fmt.Errorf("gagal mengirim email OTP: %w", err)
	}
	return nil
}

func (s *Service) VerifyOTP(ctx context.Context, email, code string) (Session, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	code = strings.TrimSpace(code)
	if !validEmail(email) || len(code) != 6 {
		return Session{}, ErrInvalidOTP
	}
	if s.rdb == nil {
		return Session{}, ErrOTPUnavailable
	}
	stored, err := s.rdb.Get(ctx, "otp:"+email).Result()
	if err != nil {
		return Session{}, ErrInvalidOTP
	}
	expected := otpHash(email, code, s.secret)
	if subtle.ConstantTimeCompare([]byte(stored), []byte(expected)) != 1 {
		return Session{}, ErrInvalidOTP
	}
	s.rdb.Del(ctx, "otp:"+email)
	u, err := s.findOrCreate(ctx, email, strings.Split(email, "@")[0])
	if err != nil {
		return Session{}, err
	}
	return s.newSession(ctx, u)
}

// GoogleLogin verifies a Google ID token (from Google Identity Services).
func (s *Service) GoogleLogin(ctx context.Context, credential string) (Session, error) {
	if s.ext.GoogleClientID == "" {
		return Session{}, ErrOAuthNotConfigured
	}
	credential = strings.TrimSpace(credential)
	if credential == "" {
		return Session{}, ErrInvalidOAuth
	}
	endpoint := "https://oauth2.googleapis.com/tokeninfo?id_token=" + url.QueryEscape(credential)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Session{}, ErrInvalidOAuth
	}
	res, err := authHTTP.Do(req)
	if err != nil {
		return Session{}, ErrInvalidOAuth
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Session{}, ErrInvalidOAuth
	}
	var info struct {
		Email         string `json:"email"`
		EmailVerified string `json:"email_verified"`
		Name          string `json:"name"`
		Aud           string `json:"aud"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&info); err != nil {
		return Session{}, ErrInvalidOAuth
	}
	if info.Aud != s.ext.GoogleClientID || info.Email == "" || info.EmailVerified != "true" {
		return Session{}, ErrInvalidOAuth
	}
	name := strings.TrimSpace(info.Name)
	if name == "" {
		name = strings.Split(info.Email, "@")[0]
	}
	u, err := s.findOrCreate(ctx, strings.ToLower(info.Email), name)
	if err != nil {
		return Session{}, err
	}
	return s.newSession(ctx, u)
}

func (s *Service) findOrCreate(ctx context.Context, email, name string) (User, error) {
	u, err := s.repo.ByEmail(ctx, email)
	if err == nil {
		return u, nil
	}
	if !errors.Is(err, ErrUserNotFound) {
		return User{}, err
	}
	// OTP/OAuth accounts have no password; store a random one so password
	// login cannot be used for them.
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return User{}, err
	}
	hash, err := bcrypt.GenerateFromPassword(random, bcrypt.DefaultCost)
	if err != nil {
		return User{}, err
	}
	u, err = s.repo.Create(ctx, email, string(hash), name)
	if errors.Is(err, ErrEmailTaken) {
		return s.repo.ByEmail(ctx, email)
	}
	return u, err
}

func (s *Service) sendOTP(email, code string) error {
	body := fmt.Sprintf("Kode verifikasi Rakenlabas Anda: %s\nBerlaku 10 menit. Abaikan email ini jika bukan Anda.\r\n", code)
	if s.ext.SMTPHost == "" {
		slog.Info("otp code (SMTP not configured)", "email", email, "code", code)
		return nil
	}
	port := s.ext.SMTPPort
	if port == 0 {
		port = 587
	}
	from := s.ext.SMTPFrom
	if from == "" {
		from = "no-reply@rakenlabas.com"
	}
	msg := "From: Rakenlabas <" + from + ">\r\n" +
		"To: " + email + "\r\n" +
		"Subject: Kode verifikasi Rakenlabas\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n\r\n" + body
	var auth smtp.Auth
	if s.ext.SMTPUser != "" {
		auth = smtp.PlainAuth("", s.ext.SMTPUser, s.ext.SMTPPass, s.ext.SMTPHost)
	}
	addr := fmt.Sprintf("%s:%d", s.ext.SMTPHost, port)
	return smtp.SendMail(addr, auth, from, []string{email}, []byte(msg))
}

func sixDigitCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func otpHash(email, code string, secret []byte) string {
	return hashToken(email + ":" + code + ":" + string(secret))
}
