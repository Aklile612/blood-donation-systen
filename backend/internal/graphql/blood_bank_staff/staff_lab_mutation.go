package bloodbankstaff

import (
	"blood-donation-backend/internal/graphql"
	"context"
	"time"

	hasura "github.com/machinebox/graphql"
)

type LabResultInput struct {
	DiseaseScreeningResults string `json:"disease_screening_results"`
	IsSafe                  bool   `json:"is_safe"`
	BloodType               string `json:"blood_type"`
}

func UpdateLabResults(donationID string, input LabResultInput, status string, workplaceID string, token string) error {

	var res1 struct {
		UpdateHealthCheck struct {
			Returning []struct {
				ID string `json:"id"`
			} `json:"returning"`
		} `json:"update_health_checks"`
		UpdateDonation struct {
			ID      string `json:"id"`
			Status  string `json:"status"`
			DonorID string `json:"donor_id"`
		} `json:"update_donations_by_pk"`
	}

	today := time.Now().Format("2006-01-02")

	req1 := hasura.NewRequest(`
mutation($donationID: uuid!, $disease_screening_results: String!, $is_safe: Boolean!, $status: donation_status_enum!, $donation_date: timestamp!) {
  update_health_checks(where: {donation_id: {_eq: $donationID}}, _set: {disease_screening_results: $disease_screening_results, is_safe: $is_safe}) {
    returning { id }
  }
  update_donations_by_pk(pk_columns: {id: $donationID}, _set: {status: $status, donation_date: $donation_date}) {
    id
    status
    donor_id
  }
}
`)
	req1.Var("donationID", donationID)
	req1.Var("disease_screening_results", input.DiseaseScreeningResults)
	req1.Var("is_safe", input.IsSafe)
	req1.Var("status", status)
	req1.Var("donation_date", today+"T00:00:00")
	req1.Header.Set("Authorization", "Bearer "+token)
	req1.Header.Set("x-hasura-role", "blood_bank_staff")

	if err := graphql.Client.Run(context.Background(), req1, &res1); err != nil {
		return err
	}

	// Step 2: if approved, insert into blood_inventory and update last_donation_date
	if status == "approved" {
		donorID := res1.UpdateDonation.DonorID

		var res2 struct {
			InsertInventory struct {
				ID string `json:"id"`
			} `json:"insert_blood_inventory_one"`
		}
		req2 := hasura.NewRequest(`
mutation($donationID: uuid!, $blood_type: String!, $quantity: Int!) {
  insert_blood_inventory_one(object: {
    donation_id: $donationID,
    blood_type: $blood_type,
    quantity: $quantity,
    is_safe: true
  }) {
    id
  }
}
`)
		req2.Var("donationID", donationID)
		req2.Var("blood_type", input.BloodType)
		req2.Var("quantity", 1)
		req2.Header.Set("Authorization", "Bearer "+token)
		req2.Header.Set("x-hasura-role", "blood_bank_staff")

		if err := graphql.Client.Run(context.Background(), req2, &res2); err != nil {
			return err
		}

		// Step 3: update last_donation_date on the donor record
		if donorID != "" {
			var res3 struct {
				UpdateDonor struct {
					ID string `json:"id"`
				} `json:"update_donors_by_pk"`
			}
			req3 := hasura.NewRequest(`
mutation($donorID: uuid!, $today: date!) {
  update_donors_by_pk(pk_columns: {id: $donorID}, _set: {last_donation_date: $today}) {
    id
  }
}
`)
			req3.Var("donorID", donorID)
			req3.Var("today", today)
			req3.Header.Set("Authorization", "Bearer "+token)
			req3.Header.Set("x-hasura-role", "blood_bank_staff")

			if err := graphql.Client.Run(context.Background(), req3, &res3); err != nil {
				return err
			}
		}
	}

	return nil
}
