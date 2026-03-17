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
                                        blood_type: {_eq: $blood_type},
                                        is_safe: {_eq: true},
                                        _or: [
                                                { expiry_date: {_gt: "now()"} },
                                                { expiry_date: {_is_null: true} }
                                        ],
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

func GetGroupedInventory(bloodTypeFilter, token string) (map[string]int, error) {
        req := hasura.NewRequest(`
                query {
                        blood_inventory(where: {
                                is_safe: {_eq: true},
                                _or: [
                                        { expiry_date: {_gt: "now()"} },
                                        { expiry_date: {_is_null: true} }
                                ],
                                quantity: {_gt: 0}
                        }) {
                                blood_type
                                quantity
                        }
                }
        `)
        req.Header.Set("Authorization", token)

	var resp struct {
		Inventory []struct {
			BloodType string `json:"blood_type"`
			Quantity  int    `json:"quantity"`
		} `json:"blood_inventory"`
	}

	err := graphql.Client.Run(context.Background(), req, &resp)
	if err != nil {
		return nil, err
	}

	grouped := make(map[string]int)
	for _, item := range resp.Inventory {
		if bloodTypeFilter != "" && item.BloodType != bloodTypeFilter {
			continue
		}
		grouped[item.BloodType] += item.Quantity
	}

	return grouped, nil
}

func GetDonorIDFromInventory(inventoryID, token string) (string, error) {
	req := hasura.NewRequest(`
		query($id: uuid!) {
			blood_inventory_by_pk(id: $id) {
				donation {
					donor {
						user_id
					}
				}
			}
		}
	`)
	
	req.Var("id", inventoryID)
	req.Header.Set("Authorization", token)
	req.Header.Set("x-hasura-admin-secret", token)
	
	var resp struct {
		BloodInventory *struct {
			Donation struct {
				Donor struct {
					UserID string `json:"user_id"`
				} `json:"donor"`
			} `json:"donation"`
		} `json:"blood_inventory_by_pk"`
	}
	
	err := graphql.Client.Run(context.Background(), req, &resp)
	if err != nil {
		return "", err
	}
	
	if resp.BloodInventory == nil || resp.BloodInventory.Donation.Donor.UserID == "" {
		return "", nil // Not found
	}
	
	return resp.BloodInventory.Donation.Donor.UserID, nil
}