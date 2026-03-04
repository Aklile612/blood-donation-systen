package models

type InventoryUnit struct {
	ID         string `json:"id"`
	BloodType  string `json:"blood_type"`
	Quantity   int    `json:"quantity"`
	ExpiryDate string `json:"expiry_date"`
}