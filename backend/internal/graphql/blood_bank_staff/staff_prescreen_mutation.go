package bloodbankstaff

import (
"blood-donation-backend/internal/graphql"
"context"

hasura "github.com/machinebox/graphql"
)

type PreScreenInput struct {
Hemoglobin    float64 `json:"hemoglobin"`
BloodPressure string  `json:"blood_pressure"`
}

func RecordPreScreenVitals(donationID string, input PreScreenInput, token string) error {
var res struct {
InsertHealthCheck struct {
ID string `json:"id"`
} `json:"insert_health_checks_one"`
UpdateDonation struct {
ID     string `json:"id"`
Status string `json:"status"`
} `json:"update_donations_by_pk"`
}

// Create health check with pending disease results and set donation to testing
req := hasura.NewRequest(`
mutation($donationID: uuid!, $hemoglobin: numeric!, $blood_pressure: String!, $status: donation_status_enum!){
insert_health_checks_one(object :{
donation_id: $donationID,
hemoglobin: $hemoglobin,
blood_pressure: $blood_pressure,
disease_screening_results: "pending lab",
is_safe: false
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
req.Var("status", "testing")
req.Var("hemoglobin", input.Hemoglobin)
req.Var("blood_pressure", input.BloodPressure)

req.Header.Set("Authorization", "Bearer "+token)
req.Header.Set("x-hasura-role", "blood_bank_staff")
err := graphql.Client.Run(context.Background(), req, &res)

return err
}
