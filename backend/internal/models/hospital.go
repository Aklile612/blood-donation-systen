package models

type Hospital struct {
	ID          string  `json:"id"`
	UserID      string  `json:"user_id"`
	Name        string  `json:"name"`
	Address     string  `json:"address"`
	ContactInfo *string `json:"contact_info,omitempty"`
}
