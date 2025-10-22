package models

import "time"

type DonerRegisterRequest struct {
	FullName         string `json:"full_name" binding:"required"`
	Email            string `json:"email" binding:"required"`
	Password         string `json:"password" binding:"required"`
	FaydaID          string `json:"fayda_id" binding:"required"`
	BloodType        string `json:"blood_type" binding:"required"`
	DateOfBirth      string `json:"date_of_birth" binding:"required"`
	Address          string `json:"address" `
	LastDonationDate string `json:"last_donation_date"`
}

// User represents a row in the "users" table
type User struct {
	ID           string    `json:"id"`                     // UUID primary key
	FullName     string    `json:"full_name"`              // Full name
	Email        string    `json:"email"`                  // Email address
	PasswordHash string    `json:"password_hash"`          // Hashed password
	PhoneNumber  *string   `json:"phone_number,omitempty"` // Optional
	Role         string    `json:"role"`                   // user_role_enum
	IsApproved   bool      `json:"is_approved"`            // true for auto-approved donors
	CreatedAt    time.Time `json:"created_at"`             // timestamp
	FirstLogin  bool      `json:"first_login"`
}
