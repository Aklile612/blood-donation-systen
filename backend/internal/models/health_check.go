package models

type HealthCheck struct {
	ID                    string  `json:"id"`
	DonationID            string  `json:"donation_id"`
	Hemoglobin            float64 `json:"hemoglobin"`
	BloodPressure         string  `json:"blood_pressure"`
	DiseaseScreeningResults string `json:"disease_screening_results"`
	IsSafe                bool    `json:"is_safe"`
}
