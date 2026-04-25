package storage

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type Email struct {
	ID           int64        `json:"id"`
	Sender       string       `json:"sender"`
	Recipients   string       `json:"recipients"`
	Subject      string       `json:"subject"`
	DateReceived time.Time    `json:"date_received"`
	BodyText     string       `json:"body_text"`
	BodyHTML     string       `json:"body_html"`
	RawHeaders   string       `json:"raw_headers"`
	RawSource    []byte       `json:"raw_source"`
	Attachments  []Attachment `json:"attachments,omitempty"`
}

type Attachment struct {
	ID          int64  `json:"id"`
	EmailID     int64  `json:"email_id"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	SizeBytes   int64  `json:"size_bytes"`
	Content     []byte `json:"content"`
}

type Store interface {
	SaveEmail(email *Email) error
	ListEmails(query string) ([]Email, error)
	GetEmailByID(id int64) (*Email, error)
	GetAttachmentByID(id int64) (*Attachment, error)
	ClearAll() error
	Close() error
}

type SQLiteStore struct {
	db *sql.DB
}

func NewSQLiteStore(dbPath string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	s := &SQLiteStore{db: db}
	if err := s.migrate(); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return s, nil
}

func (s *SQLiteStore) migrate() error {
	query := `
	CREATE TABLE IF NOT EXISTS emails (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sender TEXT,
		recipients TEXT,
		subject TEXT,
		date_received DATETIME,
		body_text TEXT,
		body_html TEXT,
		raw_headers TEXT,
		raw_source BLOB
	);
	CREATE TABLE IF NOT EXISTS attachments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email_id INTEGER,
		filename TEXT,
		content_type TEXT,
		size_bytes INTEGER,
		content BLOB,
		FOREIGN KEY(email_id) REFERENCES emails(id) ON DELETE CASCADE
	);
	CREATE INDEX IF NOT EXISTS idx_emails_date ON emails(date_received DESC);
	`
	_, err := s.db.Exec(query)
	return err
}

func (s *SQLiteStore) SaveEmail(email *Email) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`
		INSERT INTO emails (sender, recipients, subject, date_received, body_text, body_html, raw_headers, raw_source)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		email.Sender, email.Recipients, email.Subject, email.DateReceived, email.BodyText, email.BodyHTML, email.RawHeaders, email.RawSource)
	if err != nil {
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	email.ID = id

	for _, att := range email.Attachments {
		_, err := tx.Exec(`
			INSERT INTO attachments (email_id, filename, content_type, size_bytes, content)
			VALUES (?, ?, ?, ?, ?)`,
			id, att.Filename, att.ContentType, att.SizeBytes, att.Content)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *SQLiteStore) ListEmails(search string) ([]Email, error) {
	query := `SELECT id, sender, recipients, subject, date_received FROM emails`
	var args []interface{}

	if search != "" {
		query += ` WHERE sender LIKE ? OR recipients LIKE ? OR subject LIKE ?`
		pattern := "%" + search + "%"
		args = append(args, pattern, pattern, pattern)
	}

	query += ` ORDER BY date_received DESC`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var emails []Email
	for rows.Next() {
		var e Email
		if err := rows.Scan(&e.ID, &e.Sender, &e.Recipients, &e.Subject, &e.DateReceived); err != nil {
			return nil, err
		}
		emails = append(emails, e)
	}
	return emails, nil
}

func (s *SQLiteStore) GetEmailByID(id int64) (*Email, error) {
	var e Email
	err := s.db.QueryRow(`
		SELECT id, sender, recipients, subject, date_received, body_text, body_html, raw_headers, raw_source 
		FROM emails WHERE id = ?`, id).
		Scan(&e.ID, &e.Sender, &e.Recipients, &e.Subject, &e.DateReceived, &e.BodyText, &e.BodyHTML, &e.RawHeaders, &e.RawSource)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	rows, err := s.db.Query(`SELECT id, filename, content_type, size_bytes FROM attachments WHERE email_id = ?`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	e.Attachments = []Attachment{}
	for rows.Next() {
		var a Attachment
		if err := rows.Scan(&a.ID, &a.Filename, &a.ContentType, &a.SizeBytes); err != nil {
			return nil, err
		}
		e.Attachments = append(e.Attachments, a)
	}

	return &e, nil
}

func (s *SQLiteStore) GetAttachmentByID(id int64) (*Attachment, error) {
	var a Attachment
	err := s.db.QueryRow(`SELECT id, email_id, filename, content_type, size_bytes, content FROM attachments WHERE id = ?`, id).
		Scan(&a.ID, &a.EmailID, &a.Filename, &a.ContentType, &a.SizeBytes, &a.Content)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *SQLiteStore) ClearAll() error {
	_, err := s.db.Exec(`DELETE FROM attachments; DELETE FROM emails;`)
	return err
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}
