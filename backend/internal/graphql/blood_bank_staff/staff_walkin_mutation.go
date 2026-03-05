package bloodbankstaff

import (
	"blood-donation-backend/internal/graphql"
	"context"

	hasura "github.com/machinebox/graphql"
)

func CreateWalkinDonation(donorID, bloodBankID, token string) (string, error) {
	var resp struct {
		InsertDonationOne struct {
			ID string `json:"id"`
		} `json:"insert_donations_one"`
	}

	req := hasura.NewRequest(`
                mutation($donorID: uuid!, $bloodBankID: uuid!){
                        insert_donations_one(objeMissing CreateWalkinDonation Function
The handler calls bloodbankstaff.CreateWalkinDonation, but this function doesn't exist yet in staff_donations.go! This function needs to actually send an insert_donations_one GraphQL mutation to your Hasura database to literally create the new row without an appointment. (Also, Hasura needs permission: currently blood_bank_staff has insert permissions on donations, but you didn't check the blood_bank_id columct: {
                                donor_id: $donorID,
                                blood_bank_id: $bloodBankID,
                                status: "pending",
                                donation_date: "now"
                        }){
                                id
                        }
                }
        `)

	req.Var("donorID", donorID)
	req.Var("bloodBankID", bloodBankID)

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("x-hasura-role", "blood_bank_staff")

	err := graphql.Client.Run(context.Background(),req,&resp)

	if err != nil{
		return "",err
	}

	return resp.InsertDonationOne.ID,nil



}