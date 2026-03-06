package doner

import (
	"blood-donation-backend/internal/config"
	"blood-donation-backend/internal/graphql"
	"context"
	"fmt"

	hasura "github.com/machinebox/graphql"
)

func GetLastDonationDate(donerID, token string) (string, error) {
	var resp struct {
		Donations []struct {
			DonationDate string `json:"donation_date"`
		} `json:"donations"`
	}
	req := hasura.NewRequest(`
		query($userID:uuid!){
			donations(where:{donor:{user_id:{_eq: $userID}}},order_by:{donation_date:desc},limit:1){
				donation_date
			}
		}
	`)

	req.Var("userID", donerID)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("x-hasura-role", "donor")
	req.Header.Set("x-hasura-user-id", donerID)

	err := graphql.Client.Run(context.Background(), req, &resp)
	if err != nil {
		fmt.Println("❌ Hasura error:", err)
		return "", err
	}

	if len(resp.Donations) == 0 {
		return "", nil
	}

	return resp.Donations[0].DonationDate, nil

}



func AdminGetLastDonationDate(donerID string) (string, error) {
    var adminSecret = config.LoadADMINSecret()

    var resp struct {
        Donations []struct {
            DonationDate string `json:"donation_date"`
        } `json:"donations"`
    }
    req := hasura.NewRequest(`
        query($userID:uuid!){
            donations(where:{donor:{user_id:{_eq: $userID}}},order_by:{donation_date:desc},limit:1){
                donation_date
            }
        }
    `)

    req.Var("userID", donerID)
    req.Header.Set("x-hasura-admin-secret", string(adminSecret))

    err := graphql.Client.Run(context.Background(), req, &resp)
    if err != nil {
        fmt.Println("Hasura admin error:", err)
        return "", err
    }

    if len(resp.Donations) == 0 {
        return "", nil
    }

    return resp.Donations[0].DonationDate, nil
}
