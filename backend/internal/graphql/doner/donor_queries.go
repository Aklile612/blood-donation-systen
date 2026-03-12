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
		Donors []struct {
			LastDonationDate string `json:"last_donation_date"`
		} `json:"donors"`
	}
	req := hasura.NewRequest(`
		query($userID: uuid!) {
			donors(where: {user_id: {_eq: $userID}}, limit: 1) {
				last_donation_date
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

	if len(resp.Donors) == 0 || resp.Donors[0].LastDonationDate == "" {
		return "", nil
	}

	return resp.Donors[0].LastDonationDate, nil

}



func AdminGetLastDonationDate(donerID string) (string, error) {
    var adminSecret = config.LoadADMINSecret()

    var resp struct {
        Donors []struct {
            LastDonationDate string `json:"last_donation_date"`
        } `json:"donors"`
    }
    req := hasura.NewRequest(`
        query($userID: uuid!) {
            donors(where: {user_id: {_eq: $userID}}, limit: 1) {
                last_donation_date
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

    if len(resp.Donors) == 0 || resp.Donors[0].LastDonationDate == "" {
        return "", nil
    }

    return resp.Donors[0].LastDonationDate, nil
}
