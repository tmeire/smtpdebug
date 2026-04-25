package smtp

import (
	"bytes"
	"errors"
	"io"
	"log"
	"strings"
	"time"

	"github.com/jhillyerd/enmime"
	"github.com/tmeire/smtpdebug/internal/storage"
)

// Backend implements smtp.Backend
type Backend struct {
	Store storage.Store
}

func (b *Backend) NewSession(c *smtp.Conn) (smtp.Session, error) {
	return &Session{backend: b}, nil
}

func (b *Backend) AuthMechanisms() []string {
	return []string{"PLAIN", "LOGIN"}
}

// Session implements smtp.Session
type Session struct {
	backend *Backend
	from    string
	to      []string
}

func (s *Session) AuthPlain(username, password string) error {
	return nil
}

func (s *Session) AuthLogin(username, password string) error {
	return nil
}

func (s *Session) Mail(from string, opts *smtp.MailOptions) error {
	s.from = from
	return nil
}

func (s *Session) Rcpt(to string, opts *smtp.RcptOptions) error {
	s.to = append(s.to, to)
	return nil
}

func (s *Session) Data(r io.Reader) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}

	go s.handleMessage(data)
	return nil
}

func (s *Session) Reset() {}

func (s *Session) Logout() error {
	return nil
}

func (s *Session) handleMessage(data []byte) {
	env, err := enmime.ReadEnvelope(bytes.NewReader(data))
	if err != nil {
		log.Printf("Failed to parse MIME: %v", err)
		return
	}

	// Extract headers by finding the first double CRLF
	headerEnd := bytes.Index(data, []byte("\r\n\r\n"))
	if headerEnd == -1 {
		headerEnd = len(data)
	}

	email := &storage.Email{
		Sender:       s.from,
		Recipients:   strings.Join(s.to, ", "),
		Subject:      env.GetHeader("Subject"),
		DateReceived: time.Now(),
		BodyText:     env.Text,
		BodyHTML:     env.HTML,
		RawHeaders:   string(data[:headerEnd]),
		RawSource:    data,
	}

	// If sender is empty in SMTP session, try to get it from headers
	if email.Sender == "" {
		email.Sender = env.GetHeader("From")
	}

	for _, att := range env.Attachments {
		email.Attachments = append(email.Attachments, storage.Attachment{
			Filename:    att.FileName,
			ContentType: att.ContentType,
			SizeBytes:   int64(len(att.Content)),
			Content:     att.Content,
		})
	}

	// Also check for inline attachments
	for _, att := range env.Inlines {
		email.Attachments = append(email.Attachments, storage.Attachment{
			Filename:    att.FileName,
			ContentType: att.ContentType,
			SizeBytes:   int64(len(att.Content)),
			Content:     att.Content,
		})
	}

	if err := s.backend.Store.SaveEmail(email); err != nil {
		log.Printf("Failed to save email: %v", err)
	}
}

// RunServer starts the SMTP server
func RunServer(addr string, store storage.Store) *smtp.Server {
	be := &Backend{Store: store}
	s := smtp.NewServer(be)

	s.Addr = addr
	s.Domain = "localhost"
	s.ReadTimeout = 10 * time.Second
	s.WriteTimeout = 10 * time.Second
	s.MaxMessageBytes = 1024 * 1024 * 50 // 50MB
	s.MaxRecipients = 50
	s.AllowInsecureAuth = true

	go func() {
		if err := s.ListenAndServe(); err != nil && !errors.Is(err, smtp.ErrServerClosed) {
			log.Fatalf("SMTP server error: %v", err)
		}
	}()

	return s
}
