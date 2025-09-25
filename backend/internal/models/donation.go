package models



// Donor represents a row in the "donors" table
type Donor struct {
	ID               string  `json:"id"`
	UserID           string  `json:"user_id"`
	FaydaID          string  `json:"fayda_id"`
	BloodType        string  `json:"blood_type"`
	DateOfBirth      string  `json:"date_of_birth"` // string is easier here
	Address          *string `json:"address,omitempty"`
	LastDonationDate *string `json:"last_donation_date,omitempty"`
}
