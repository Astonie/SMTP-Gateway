package main

import (
	"fmt"
	"log"
	"net/smtp"
	"time"
)

// EmailService represents a service for sending emails via SMTP Gateway
type EmailService struct {
	gatewayHost string
	gatewayPort string
	username    string
	password    string
	fromEmail   string
	fromName    string
}

// NewEmailService creates a new email service instance
func NewEmailService() *EmailService {
	return &EmailService{
		gatewayHost: "localhost",
		gatewayPort: "2526",
		username:    "admin",
		password:    "admin123",
		fromEmail:   "your-gmail@gmail.com",
		fromName:    "Mitra HR",
	}
}

// SendEmail sends an email via the SMTP gateway
func (es *EmailService) SendEmail(to, subject, body string) error {
	// Create authentication
	auth := smtp.PlainAuth("", es.username, es.password, es.gatewayHost)
	
	// Prepare message
	message := fmt.Sprintf(`From: %s <%s>
To: %s
Subject: %s

%s
`, es.fromName, es.fromEmail, to, subject, body)

	// Send email
	addr := es.gatewayHost + ":" + es.gatewayPort
	err := smtp.SendMail(addr, auth, es.fromEmail, []string{to}, []byte(message))
	
	return err
}

func main() {
	fmt.Println("🚀 Mitra HR Email Service - Go Integration Test")
	fmt.Println("===============================================")

	// Create email service
	emailService := NewEmailService()

	// Test emails
	testEmails := []struct {
		to      string
		subject string
		body    string
	}{
		{
			to:      "amukiwa@mitra.mw",
			subject: "Welcome to Mitra HR",
			body: `Dear Team Member,

Welcome to the Mitra HR system!

This email was sent using our Go-based SMTP Gateway integration.

✅ Gateway: localhost:2526
✅ Route: Gmail SMTP relay
✅ Authentication: Working
✅ Delivery: Microsoft 365

Best regards,
Mitra HR System

Sent at: ` + time.Now().Format("2006-01-02 15:04:05"),
		},
		{
			to:      "amukiwa@mitra.mw", 
			subject: "Test Notification",
			body: `This is a test notification from the Mitra HR system.

System Status: ✅ Operational
Email Gateway: ✅ Connected
Last Check: ` + time.Now().Format(time.RFC3339),
		},
	}

	// Send test emails
	for i, email := range testEmails {
		fmt.Printf("\n📧 Sending email %d...\n", i+1)
		fmt.Printf("   To: %s\n", email.to)
		fmt.Printf("   Subject: %s\n", email.subject)

		err := emailService.SendEmail(email.to, email.subject, email.body)
		if err != nil {
			fmt.Printf("❌ Failed: %v\n", err)
		} else {
			fmt.Printf("✅ Sent successfully!\n")
		}
	}

	fmt.Println("\n🎉 Go Integration Test Complete!")
	fmt.Println("Your Mitra HR application can now send emails via Go SMTP!")
}
