package hospitals

import (
	"blood-donation-backend/internal/graphql"
	"blood-donation-backend/internal/models"
	"context"

	hasura "github.com/machinebox/graphql"
)


func FetchAvailableUnits(bloodType,token string)([]models.InventoryUnit,error){
	var resp struct{

		Units []models.InventoryUnit `json:"blood_inventory"`
	}

	req:= hasura.NewRequest(`
		query($blood_type: String!){
			blood_inventory(
				where: {
					blood_type: $blood_type,
					is_safe: {_eq: true},
					expiry_date: {_gt:now()},
					quantity: {_gt: 0}
				},
				order_by: {collection_date: asc}
			){
				id
				quantity	
			}
		}
	`)

	req.Var("blood_type", bloodType)
	req.Header.Set("Authorization", token)

	err := graphql.Client.Run(context.Background(),req,&resp)

	if err != nil{
		return nil,err
	} 

	return resp.Units,nil

}