package graphql

import (
	"blood-donation-backend/internal/config"
	"context"

	hasura "github.com/machinebox/graphql"
)

func UpdatePassword(userID, hashedPassword string) error {
	var adminSecret = config.LoadADMINSecret()

	var resp struct {
		UpdateUser struct {
			ID string `json:"id"`
		} `json:"update_users_by_pk"`
	}

	req := hasura.NewRequest(`
		mutation($userID: uuid!, $password: String!) {
			update_users_by_pk(
				pk_columns: { id: $userID },
				_set: {
					password_hash: $password,
					first_login: false
				}
			) {
				id
			}
		}
	`)

	req.Var("userID", userID)
	req.Var("password", hashedPassword)
	req.Header.Set("x-hasura-admin-secret", string(adminSecret))

	err := Client.Run(context.Background(), req, &resp)
	return err
}
