package bloodbankstaff

import (
	"blood-donation-backend/internal/graphql"
	"context"

	hasura "github.com/machinebox/graphql"
)

type LabResultInput struct {
	DiseaseScreeningResults string `json:"disease_screening_results"`
	IsSafe                  bool   `json:"is_safe"`
	BloodType               string `json:"blood_type"`
}

func UpdateLabResults(donationID string, input LabResultInput, status string, workplaceID string, token string) error {
	var res struct {
		UpdateHealthCheck struct {
			Returning []struct {
				ID string `json:"id"`
			} `json:"returning"`
		} `json:"update_health_checks"`

		UpdateDonation struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"update_donations_by_pk"`

		InsertInventory struct {
			ID string `json:"id"`
		} `json:"insert_blood_inventory_one"`
	}

	mutationString := `
	mutation($donationID: uuid!, $disease_screening_results: String!, $is_safe: Boolean!, $status: donation_status_enum!) {
	update_health_checks(where: {donation_id: {_eq: $donationID}}, _set: {disease_screening_results: $disease_screening_results, is_safe: $is_safe}) {
	returning {
			id
			}
		}
	update_donations_by_pk(pk_columns: {id: $donationID}, _set: {status: $status}) {
	id
	status
	}
	`

	if status == "approved" {
		mutationString += `
		insert_blood_inventory_one(object: {
			blood_bank_id: "` + workplaceID + `",
			blood_group: "` + input.BloodType + `",
			quantity: 1.0,
			status: "available",
			expiry_date: "now" 
			}) {
			id
			}
		`
	}

	mutationString += `}`

	req := hasura.NewRequest(mutationString)
	req.Var("donationID", donationID)
	req.Var("disease_screening_results", input.DiseaseScreeningResults)
	req.Var("is_safe", input.IsSafe)
	req.Var("status", status)

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("x-hasura-role", "blood_bank_staff")

	err := graphql.Client.Run(context.Background(), req, &res)
	return err
}
