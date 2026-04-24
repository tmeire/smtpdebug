# Design Document: Debug SMTP Server

## 1. Overview
The Debug SMTP Server is a development tool designed to capture and inspect emails during local development. It provides an SMTP interface to receive emails and a web interface to view and analyze them.

## 2. Technical Stack
- **Backend:** Go 1.25+
- **SMTP Library:** `github.com/emersion/go-smtp`
- **MIME Parsing:** `github.com/jhillyerd/enmime`
- **Database:** SQLite (via `modernc.org/sqlite` for a CGO-free experience)
- **Frontend:** Go `html/template`, HTMX (for interactivity), Modern CSS (no frameworks)
- **Web Server:** Standard `net/http`

## 3. Database Schema
### `emails`
- `id`: INTEGER PRIMARY KEY AUTOINCREMENT
- `sender`: TEXT
- `recipients`: TEXT (comma-separated or JSON array)
- `subject`: TEXT
- `date_received`: DATETIME
- `body_text`: TEXT
- `body_html`: TEXT
- `raw_headers`: TEXT
- `raw_source`: BLOB

### `attachments`
- `id`: INTEGER PRIMARY KEY AUTOINCREMENT
- `email_id`: INTEGER (FOREIGN KEY)
- `filename`: TEXT
- `content_type`: TEXT
- `size_bytes`: INTEGER
- `content`: BLOB

## 4. Architecture

### 4.1 SMTP Ingestion
- A background SMTP server listens on a configurable port (default 1025).
- Every incoming message is parsed using `enmime`.
- Parsed content and metadata are persisted to the SQLite database.

### 4.2 Web Interface
- **Layout:** Two-pane responsive layout.
- **Email List (Left):**
    - Searchable via HTMX (`hx-get` on search input).
    - Reverse chronological order.
    - Shows basic metadata (From, Subject, Time).
- **Email Detail (Right):**
    - **Header:** Full metadata, protocol information, and attachment list.
    - **View Tabs:** Toggle between Plain Text and HTML.
    - **Isolation:** HTML content rendered via an `<iframe>` targeting a specific endpoint to ensure style isolation.

### 4.3 Interactivity (HTMX)
- `hx-trigger="keyup changed delay:500ms"` on the search input to filter the list.
- `hx-get` on list items to load details into the right panel.
- `hx-swap="innerHTML"` for content updates.

## 5. Directory Structure
```
smtpdebug/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── smtp/       # SMTP server logic
│   ├── storage/    # SQLite database logic
│   └── web/        # HTTP handlers and templates
├── docs/
│   └── DESIGN.md
├── public/
│   └── style.css
└── templates/
    ├── layout.html
    ├── email_list.html
    └── email_detail.html
```
