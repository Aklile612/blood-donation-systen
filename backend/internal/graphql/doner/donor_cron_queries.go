package doner

import (
	"blood-donation-backend/internal/config"
	"blood-donation-backend/internal/graphql"
	"context"

	hasura "github.com/machinebox/graphql"
)

type DonorInfo struct {
	UserID string
	Email  string
}

func GetAllDonerUserIDs()([]DonorInfo,error){
	adminSecret := config.LoadADMINSecret()

	var resp struct{
		Donors []struct{
			UserID string `json:"user_id"`
			User struct{
				Email string `json:"email"`
			}`json:"user"`
		} `json:"donors"`
	}

	req:= hasura.NewRequest(`
		query{
			donors {
				user_id
				user {
					email
				}
			}
		}
	`)

	req.Header.Set("x-hasura-admin-secret",string(adminSecret))

	err := graphql.Client.Run(context.Background(),req,&resp)

	if err != nil{
		return nil,err
	}

	var donors []DonorInfo

	for _,d := range resp.Donors{
		donors = append(donors, DonorInfo{
			UserID: d.UserID,
			Email: d.User.Email,
		})
	}

	

	return donors,nil
}