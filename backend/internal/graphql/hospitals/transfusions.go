package hospitals

import (
	"blood-donation-backend/internal/graphql"
	"context"

	hasura "github.com/machinebox/graphql"
)

func InsertTransfusion(bloodInventoryID, hospitalID, token string) error {
	req := hasura.NewRequest(`
		mutation($inventoryId: uuid!, $hospitalId: uuid!) {
			insert_transfusions_one(object: {
				blood_inventory_id: $inventoryId,
				hospital_id: $hospitalId
			}) {
				id
			}
		}
	`)

	req.Var("inventoryId", bloodInventoryID)
	req.Var("hospitalId", hospitalID)
	req.Header.Set("Authorization", token)

	return graphql.Client.Run(context.Background(), req, nil)
}
