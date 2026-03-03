package bloodbankstaff

import (
	
	hasura "github.com/machinebox/graphql"
)

type HealthCheckInput struct {
	Hemoglobin            float64 `json:"hemoglobin"`
	BloodPressure         string  `json:"blood_pressure"`
	DiseaseScreeningResults string `json:"disease_screening_results"`
	IsSafe                bool    `json:"is_safe"`
}

func RecordDonationAndHealthCheck(donationID string,input HealthCheckInput,status,token string)error{
	req:=hasura.NewRequest(`
		mutation
	`)
}