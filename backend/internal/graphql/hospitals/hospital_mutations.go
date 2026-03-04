package hospitals

import (
	"blood-donation-backend/internal/graphql"
	"context"

	hasura "github.com/machinebox/graphql"
)
func InsertBloodRequest(hospitalID,bloodType string,quantity int,token string) (string,error){
	var resp struct{
		Insert struct{
			ID string 	`json:"id"`
		} `json:"insert_blood_request_one"`
	}

	req:= hasura.NewRequest(`
		mutation($hospital_id: uuid!,$blood_type: string!,$quantity: Int!){
			insert_blood_request_one(object:{
				hospital_id: $hospital_id,
				blood_type: $blood_type,
				quantity: $quantity,
				status: $status
			}){
				id	
			}
		}
	`)

	req.Var("hospital_id",hospitalID)
	req.Var("blood_type",bloodType)
	req.Var("quantity",quantity)
	req.Header.Set("Authorization",token)


	err:= graphql.Client.Run(context.Background(),req,&resp)

	if err != nil{
		return "",err
	}

	return resp.Insert.ID,nil
}

func UpdateRequestStatus(requestID,status,token string) error{
	req:= hasura.NewRequest(`
		mutation($id: uuid!,$status: blood_request_status_enum!){
			update_blood_requests_by_pk(
				pk_columns:{id :$id},
				_set: {status: $status}
			){
				id	
			}
		
		}
	`)	

	req.Var("id",requestID)
	req.Var("status",status)

	req.Header.Set("Authorization",token)

	return graphql.Client.Run(context.Background(),req,nil)
}