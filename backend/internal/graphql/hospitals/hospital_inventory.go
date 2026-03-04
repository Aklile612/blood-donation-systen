package hospitals

import (
	"blood-donation-backend/internal/graphql"
	"context"

	hasura "github.com/machinebox/graphql"
)
func DeductInventoryUnit(inventoryID string,amount int,token string) error{

	req := hasura.NewRequest(`
		mutation($id: uuid!,$amount: Int!){
			update_blood_inventory_by_pk(
				pk_colomuns:{id: $id},
				_inc: {quantity: -$amount}
			){
				id	
			}
		}
	`)

	req.Var("id",inventoryID)
	req.Var("amount",amount)

	req.Header.Set("Authorization",token)

	return graphql.Client.Run(context.Background(),req,nil)
}