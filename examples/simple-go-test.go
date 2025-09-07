package main

import (
	"fmt"
	"net/smtp"
	"time"
)

func main() {
	fmt.Println("🔧 Simple Go SMTP Gateway Test")
	fmt.Println("==============================")

	// Gateway connection details
	gatewayHost := "localhost"
	gatewayPort := "2526"
	username := "admin"
	password := "admin123"

	// Email details
	from := "your-gmail@gmail.com"
	to := "recipient@mitra.mw"
	subject := "Go SMTP Test - " + time.Now().Format("15:04:05")
	body := "This email was sent using Go directly to the SMTP Gateway!\n\nTime: " + time.Now().Format("2006-01-02 15:04:05")

	// Create message
	message := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s", from, to, subject, body)

	// Setup authentication
	auth := smtp.PlainAuth("", username, password, gatewayHost)

	// Send email
	addr := gatewayHost + ":" + gatewayPort
	fmt.Printf("📧 Sending email via Go...\n")
	fmt.Printf("   Gateway: %s\n", addr)
	fmt.Printf("   From: %s\n", from)
	fmt.Printf("   To: %s\n", to)

	err := smtp.SendMail(addr, auth, from, []string{to}, []byte(message))
	
	if err != nil {
		fmt.Printf("❌ Send failed: %v\n", err)
	} else {
		fmt.Printf("✅ Email sent successfully via Go!\n")
		fmt.Printf("🎯 Route: Go → Gateway → Gmail → Microsoft 365\n")
	}
}
