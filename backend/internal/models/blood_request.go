package models

type BloodRequest struct {
	ID         string `json:"id"`
	HospitalID string `json:"hospital_id"`
	BloodType  string `json:"blood_type"`
	Quantity   int    `json:"quantity"`
	Status     string `json:"status"` 
}