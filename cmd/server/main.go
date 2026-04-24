package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/floralynx/smtpdebug/internal/smtp"
	"github.com/floralynx/smtpdebug/internal/storage"
	"github.com/floralynx/smtpdebug/internal/web"
)

func main() {
	dbPath := "emails.sqlite"
	smtpAddr := "127.0.0.1:1025"
	httpAddr := "127.0.0.1:8025"

	store, err := storage.NewSQLiteStore(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}
	defer store.Close()

	// Start SMTP Server
	smtpServer := smtp.RunServer(smtpAddr, store)
	log.Printf("SMTP Server listening on %s", smtpAddr)

	// Set up HTTP Server
	h := &web.Handler{Store: store}
	mux := http.NewServeMux()
	mux.HandleFunc("/", h.Index)
	mux.HandleFunc("/emails", h.ListEmails)
	mux.HandleFunc("/clear", h.ClearAll)
	mux.HandleFunc("/emails/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path[len(r.URL.Path)-5:] == "/html" {
			h.GetEmailHTML(w, r)
		} else {
			h.GetEmail(w, r)
		}
	})
	mux.HandleFunc("/attachments/", h.GetAttachment)
	mux.Handle("/public/", http.StripPrefix("/public/", http.FileServer(http.Dir("public"))))

	log.Printf("Web Interface listening on http://%s", httpAddr)
	
	server := &http.Server{Addr: httpAddr, Handler: mux}
	
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	// Wait for interruption
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("Shutting down...")
	smtpServer.Close()
	server.Close()
}
