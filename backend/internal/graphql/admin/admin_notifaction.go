package admin

import (
	"blood-donation-backend/internal/config"
	"blood-donation-backend/internal/graphql"
	"context"

	hasura "github.com/machinebox/graphql"
)



func GetDonerByBloodType(bloodType string)([]string, error){
	adminSecret := config.LoadADMINSecret()

	var resp struct{
		Doners []struct{
			UserID string `json:"user_id"`
		} `json:"doners"`
	}

	req := hasura.NewRequest(`
		query($bloodType: String!){
			donors(where: {blood_type: {_eq: $bloodType}, is_eligible: {_eq: true}}){
				user_id
			}
		}
	`)

	req.Var("bloodType",bloodType)
	req.Header.Set("x-hasura-admin-secret",string(adminSecret))


	err := graphql.Client.Run(context.Background(),req,&resp)

	if err != nil{
		return nil,err
	}

	var userIDs []string
	for _,d := range resp.Doners{
		userIDs = append(userIDs, d.UserID)
	}

	return userIDs,nil
}

func InsertBulkNotification(userIDs []string,message string)error{

	adminSecret:= config.LoadADMINSecret()

	req:= hasura.NewRequest(`
		mutation($objects: [notifications_insert_input!]!){
			insert_notifications(objects,$objects){
				affected_rows
			}
		}
	`)

	var objects  []map[string]interface{}

	for _,id := range userIDs{
		objects = append(objects, map[string]interface{}{
			"user_id":id,
			"content":message,
		})
	}

	req.Var("objects",objects)
	req.Header.Set("x-hasura-admin-secret",string(adminSecret))

	return graphql.Client.Run(context.Background(),req,nil)
}