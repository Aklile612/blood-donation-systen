package doner

import (
	"blood-donation-backend/internal/graphql"
	"context"

	hasura "github.com/machinebox/graphql"
)

func GetLastDonationDate(donerID,token string) (string, error) {
	var resp struct{
		Donations []struct{
			DonationDate	string		`json:"donation_date"`
		}`json:"donations"`
	}
	req:= hasura.NewRequest(`
		query($donorID:uuid!){
			donations(where:{donor_id:{_eq: $donorID}},order_by:{donation_date:desc},limit:1){
				donation_date
			}
		}
	`)

	req.Var("donorID",donerID)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("x-hasura-role", "donor")
	req.Header.Set("x-hasura-user-id", donerID)

	err:= graphql.Client.Run(context.Background(),req,&resp)
	if err != nil {
		return "", err
	}

	if len(resp.Donations) == 0 {
		return "", nil
	}

	return resp.Donations[0].DonationDate, nil


}