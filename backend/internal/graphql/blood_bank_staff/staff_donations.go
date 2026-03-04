package bloodbankstaff

import (
	"blood-donation-backend/internal/graphql"
	"context"

	hasura "github.com/machinebox/graphql"
)

type HealthCheckInput struct {
	Hemoglobin              float64 `json:"hemoglobin"`
	BloodPressure           string  `json:"blood_pressure"`
	DiseaseScreeningResults string  `json:"disease_screening_results"`
	IsSafe                  bool    `json:"is_safe"`
}

func RecordDonationAndHealthCheck(donationID string, input HealthCheckInput, status, token string) error {
	var res struct {
		InsertHealthCheck struct {
			ID string `json:"id"`
		} `json:"insert_health_checks_one"`

		UpdateDonation struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"update_donations_by_pk"`
	}
	req := hasura.NewRequest(`
		mutation($donationID: uuid!, $hemoglobin: numeric!, $blood_pressure: String!, $disease_screening_results: String!, $is_safe: Boolean!, $status: donation_status_enum!){
			insert_health_checks_one(object :{
				donation_id: $donationID,
				hemoglobin: $hemoglobin,
				blood_pressure: $blood_pressure,
				disease_screening_results: $disease_screening_results,
				is_safe: $is_safe
			}){
				id	
			}
			update_donations_by_pk(pk_columns:{id: $donationID}, _set: {status: $status, donation_date: "now"}){
				id
				status
			}
		}
	`)

	req.Var("donationID", donationID)
	req.Var("status", status)
	req.Var("hemoglobin", input.Hemoglobin)
	req.Var("blood_pressure", input.BloodPressure)
	req.Var("disease_screening_results", input.DiseaseScreeningResults)
	req.Var("is_safe", input.IsSafe)

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("x-hasura-role", "blood_bank_staff")
	err := graphql.Client.Run(context.Background(), req, &res)

	return err

}
