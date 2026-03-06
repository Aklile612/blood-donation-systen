package doner

import (
	"blood-donation-backend/internal/config"
	"blood-donation-backend/internal/graphql"
	"context"

	hasura "github.com/machinebox/graphql"
)


func GetAllDonerUserIDs()([]string,[]string,error){
	adminSecret := config.LoadADMINSecret()

	var resp struct{
		Donors []struct{
			UserID string `json:"user_id"`
		} `json:"donors"`
		Users []struct{
			Email string `json:"email"`
		}`json:"user"`
	}

	req:= hasura.NewRequest(`
		query(
			donors {
				user_id
				user {
					email
				}
			}
		)
	`)

	req.Header.Set("x-hasura-admin-secret",string(adminSecret))

	err := graphql.Client.Run(context.Background(),req,&resp)

	if err != nil{
		return nil,nil,err
	}

	var ids []string
	var emails []string

	for _,id := range resp.Donors{
		ids = append(ids, id.UserID)
	}

	for _,e := range resp.Users{
		emails = append(emails, e.Email)
	}

	return ids,emails,nil
}