# Implementation Plan: Debug SMTP Server

This plan outlines the step-by-step development of the Debug SMTP Server, organized into logical phases.

## Phase 1: Foundation & Storage
**Goal:** Establish the project structure and database layer.

- **Ticket 1.1: Project Initialization**
  - Initialize `go.mod`.
  - Create directory structure (`internal/`, `cmd/`, `templates/`, `public/`).
- **Ticket 1.2: Database Layer Implementation**
  - Implement SQLite initialization with schema migration (create `emails` and `attachments` tables).
  - Create `Store` interface and implementation in `internal/storage`.
  - Implement methods: `SaveEmail`, `ListEmails(query string)`, `GetEmailByID(id int)`.

## Phase 2: SMTP Ingestion Engine
**Goal:** Implement the ability to receive and parse emails.

- **Ticket 2.1: SMTP Server Setup**
  - Implement the `smtp.Backend` and `smtp.Session` interfaces using `go-smtp`.
  - Configure the server to listen on a background goroutine.
- **Ticket 2.2: MIME Parsing & Persistence**
  - Integrate `enmime` to parse raw SMTP data.
  - Map parsed data to the `Email` and `Attachment` structs.
  - Wire the SMTP handler to the `storage` layer to save incoming emails.

## Phase 3: Web Backend & Basic UI
**Goal:** Serve the web interface and the list of emails.

- **Ticket 3.1: HTTP Server & Layout**
  - Set up `net/http` router.
  - Implement base `layout.html` with two-pane CSS (Flexbox/Grid).
  - Serve static assets (HTMX, custom CSS).
- **Ticket 3.2: Email List Component**
  - Implement `/` handler to serve the main layout.
  - Implement `/emails` handler to return the partial `email_list.html`.
  - Add search functionality via HTMX.

## Phase 4: Email Inspection Details
**Goal:** Complete the email viewing experience.

- **Ticket 4.1: Detail View Handler**
  - Implement `/emails/{id}` handler to return the partial `email_detail.html`.
  - Display headers, metadata, and attachment lists.
- **Ticket 4.2: Content Toggling & Isolation**
  - Implement Tab switching for Plain Text vs HTML views using HTMX or simple JS.
  - Implement `/emails/{id}/html` endpoint that returns raw HTML for the `<iframe>` source.
- **Ticket 4.3: Attachment Downloads**
  - Implement `/attachments/{id}` endpoint to serve binary content with proper headers.

## Phase 5: Refinement & Polishing
**Goal:** Improve UX and robustness.

- **Ticket 5.1: Real-time List Updates**
  - Add simple polling to the email list via HTMX (`hx-get` with `hx-trigger="every 5s"`).
- **Ticket 5.2: UI/UX Pass**
  - Finalize CSS for a "modern" feel.
  - Add "Clear All" functionality to the database.
  - Add "Raw Protocol" view enhancement.
