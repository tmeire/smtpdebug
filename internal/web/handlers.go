package web

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"github.com/tmeire/smtpdebug/internal/storage"
)

// Go 1.16+ embed would be nice, but for now we'll load from disk for easier dev
// or we can use the provided templates path.

type Handler struct {
	Store storage.Store
}

func (h *Handler) render(w http.ResponseWriter, r *http.Request, name string, data interface{}) {
	isHX := r.Header.Get("HX-Request") == "true"

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	var tmpl *template.Template
	var err error

	if isHX {
		tmpl, err = template.ParseFiles("templates/" + name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if t := tmpl.Lookup("content"); t != nil {
			err = t.Execute(w, data)
		} else {
			err = tmpl.Execute(w, data)
		}
	} else {
		// Explicitly create a template named "layout.html" and parse the files into it.
		tmpl, err = template.New("layout.html").ParseFiles("templates/layout.html", "templates/"+name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Execute the template named "layout.html"
		err = tmpl.ExecuteTemplate(w, "layout.html", data)
	}

	if err != nil {
		fmt.Printf("[ERROR] Rendering %s (HX=%v): %v\n", name, isHX, err)
	}
}

func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, "index.html", nil)
}

func (h *Handler) ListEmails(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	emails, err := h.Store.ListEmails(query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.render(w, r, "email_list.html", map[string]interface{}{
		"Emails": emails,
	})
}

func (h *Handler) GetEmail(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/emails/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	email, err := h.Store.GetEmailByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if email == nil {
		http.NotFound(w, r)
		return
	}

	h.render(w, r, "email_detail.html", map[string]interface{}{
		"Email": email,
	})
}

func (h *Handler) ClearAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := h.Store.ClearAll(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.ListEmails(w, r)
}

func (h *Handler) GetEmailHTML(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/emails/")
	idStr = strings.TrimSuffix(idStr, "/html")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	email, err := h.Store.GetEmailByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if email == nil {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// Note: In a real app, we'd sanitize this to prevent XSS if the emails come from untrusted sources.
	// For a local debug tool, we might skip it or do minimal sanitization.
	w.Write([]byte(email.BodyHTML))
}

func (h *Handler) GetAttachment(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/attachments/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	att, err := h.Store.GetAttachmentByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if att == nil {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", att.ContentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", att.Filename))
	w.Write(att.Content)
}
