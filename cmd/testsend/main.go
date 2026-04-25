package main

import (
	"log"
	"net/smtp"
)

func main() {
	// Connect to the server, authenticate, set the sender and recipient,
	// and send the email all in one step.
	to := []string{"recipient@example.com"}
	msg := []byte("To: recipient@example.com\r\n" +
		"Subject: Test Email from smtpdebug-test\r\n" +
		"MIME-version: 1.0;\r\n" +
		"Content-Type: text/html; charset=\"UTF-8\";\r\n" +
		"\r\n" +
		"<html><body>" +
		"<h1>Test Email</h1>" +
		"<p>This is a <b>test email</b> sent to the smtpdebug server.</p>" +
		"<p>Sent at: 2026-04-25</p>" +
		"</body></html>")
	
	// We use SendMail without auth if the server doesn't require it.
	err := smtp.SendMail("127.0.0.1:1025", nil, "sender@example.com", to, msg)
	if err != nil {
		log.Fatal(err)
	}
	
	log.Println("Email sent successfully!")
}
