package graphql

import (
	"blood-donation-backend/internal/config"
	"blood-donation-backend/internal/models"
	"context"

	hasura "github.com/machinebox/graphql"
)

func InsertHospital(userID, name, address, contactInfo string) (models.Hospital,error){
	var adminSecret= config.LoadADMINSecret()
	var resp struct{
		InsertHospital struct{
			ID		string		`json:"id"`
		}`json:"insert_hospitals_one"`
	}

	req:= hasura.NewRequest(`
		mutation($userID: uuid!,$name: String!,$address:String!,$contactInfo:String){
			insert_hospitals_one(object: {
				user_id: $userID,
				name:$name,
				address:$address,
				contact_info:$contactInfo
			}){
				id	
			}
		}
	`)

	req.Var("userID",userID)
	req.Var("name",name)
	req.Var("address",address)
	if contactInfo == ""{
		req.Var("contactInfo",nil)
	}else{
		req.Var("contactInfo",contactInfo)
	}
	req.Header.Set("x-hasura-admin-secret",string(adminSecret))

	err:= Client.Run(context.Background(),req,&resp)

	if err != nil{
		return models.Hospital{},err
	}

	var ci *string
	if contactInfo != "" {
		ci = &contactInfo
	}

	return models.Hospital{
		ID: resp.InsertHospital.ID,
		UserID: userID,
		Name: name,
		Address: address,
		ContactInfo: ci,
	},nil
}