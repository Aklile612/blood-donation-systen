package graphql

import (
	"blood-donation-backend/internal/config"
	"blood-donation-backend/internal/models"
	"context"

	hasura "github.com/machinebox/graphql"
)

func InsertBloodBank(userID, name, location, contactInfo string) (models.BloodBanks,error){
	var adminSecret = config.LoadADMINSecret()
	var resp struct{
		InsertBloodBank struct{
			ID 		string   `json:"id"`
		}`json:"insert_blood_banks_one"`
	}

	req:= hasura.NewRequest(`
		mutation($userID: uuid!, $name: String!, $location:String!, $contactInfo: String){
			insert_blood_banks_one(object:{
				user_id: $userID,
				name: $name,
				location: $location,
				contact_info:$contactInfo
			}){
				id	
			}
		}
	`)
	req.Var("userID",userID)
	req.Var("name",name)
	req.Var("location",location)
	if contactInfo == ""{
		req.Var("contactInfo",nil)
	}else{
		req.Var("contactInfo",contactInfo)
	}
	req.Header.Set("x-header-admin-secret",string(adminSecret))
	err:= Client.Run(context.Background(),req,&resp)
	if err!= nil{
		return models.BloodBanks{},err
	}
	var ci *string
	if contactInfo != "" {
		ci = &contactInfo
	}

	return models.BloodBanks{
		ID:resp.InsertBloodBank.ID,
		UserID: userID,
		Name: name,
		Location: location,
		ContactInfo: ci,
	},err
}