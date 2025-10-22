package handlers

import (
	"blood-donation-backend/internal/config"
	"blood-donation-backend/internal/graphql"
	"fmt"
	"log"
	"net/http"
	"net/smtp"

	"github.com/gin-gonic/gin"
)

// Event payload from Hasura
type HasuraEvent struct {
	Event struct {
		Data struct {
			New struct {
				ID        string `json:"id"`
				UserID    string `json:"user_id"`
				StaffRole string `json:"staff_role"`
			} `json:"new"`
		} `json:"data"`
	} `json:"event"`
}

// Handler to send staff welcome email
func SendStaffEmailHandler(c *gin.Context) {
	var event HasuraEvent
	err := c.ShouldBindBodyWithJSON(&event)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event payload"})
		return
	}

	userId := event.Event.Data.New.UserID
	staffRole := event.Event.Data.New.StaffRole

	// Fetch user by ID
	user, err := graphql.GetUserByID(userId)
	if err != nil || user.ID == "" {
		log.Println("user not found for this staff email")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
		return
	}

	// Compose email (HTML)
	subject := fmt.Sprintf("Welcome to Blood Donation System (%s)", staffRole)
	body := fmt.Sprintf(`
	<html>
	<body>
		<p>Hello %s,</p>
		<p>Your account has been created as <b>%s</b> staff.</p>
		<p>Email: %s<br>
		   Temporary Password: <b>%s</b></p>
		<p><a href="https://blood-donation-system.com/login" style="display:inline-block;padding:10px 20px;background-color:#4CAF50;color:white;text-decoration:none;border-radius:5px;">Click here to log in</a></p>
	</body>
	</html>
	`, user.FullName, staffRole, user.Email, "temporary123")

	// Send email
	err = SendEmail(user.Email, subject, body)
	if err != nil {
		log.Printf("failed to send email: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot send email", "errors": err})
		return
	}

	c.JSON(200, gin.H{"message": "Staff email sent successfully"})
}

// SendEmail sends an email using Gmail SMTP with HTML content
func SendEmail(to, subject, body string) error {
	from := "aklileansa@gmail.com"
	password := string(config.LoadSTMPPassword())
	smtpHost := "smtp.gmail.com"
	smtpPort := "587"

	// Compose HTML email with headers
	msg := []byte("From: " + from + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/html; charset=\"UTF-8\"\r\n\r\n" +
		body + "\r\n")

	// Authentication
	auth := smtp.PlainAuth("", from, password, smtpHost)

	// Send email
	err := smtp.SendMail(smtpHost+":"+smtpPort, auth, from, []string{to}, msg)
	if err != nil {
		log.Printf("failed to send email: %v", err)
	} else {
		log.Printf("Email sent to: %s", to)
	}

	return err
}
