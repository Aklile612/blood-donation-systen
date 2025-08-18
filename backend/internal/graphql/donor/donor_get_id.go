package donor

import (
	"blood-donation-backend/internal/graphql"
	"context"
	"errors"

	hasura "github.com/machinebox/graphql"
)

func GetDonorIDByUserID(userID, token string) (string, error) {
	var resp struct {
		Donors []struct {
			ID string `json:"id"`
		} `json:"donors"`
	}

	req := hasura.NewRequest(`
        query($user_id:uuid!) {
            donors(where:{user_id:{_eq:$user_id}}){
                id
            }
        }
    `)
	req.Var("user_id", userID)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("x-hasura-role", "donor")
	req.Header.Set("x-hasura-user-id", userID)

	err := graphql.Client.Run(context.Background(), req, &resp)
	if err != nil {
		return "", err
	}
	if len(resp.Donors) == 0 {
		return "", errors.New("donor record not found")
	}

	return resp.Donors[0].ID, nil
}
