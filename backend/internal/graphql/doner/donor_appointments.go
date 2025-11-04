package doner

import (
	"blood-donation-backend/internal/graphql"
	"context"
	"time"

	hasura "github.com/machinebox/graphql"
)

func BookDonationAppointment(donerID, bloodBankID string, appointmentDate time.Time,token string)(string,error){
	var resp struct{
		InsertDonation struct{
			ID   string   `json:"id"`
		}`json:"insert_donations_one"`
	}

	req:=hasura.NewRequest(`
		mutation($donor_id:uuid!,$blood_bank_id:uuid!,$appointment_date:timestamp!){
			insert_donations_one(object:{
				donor_id:$donor_id,
				appointment_date:$appointment_date,
				blood_bank_id:$blood_bank_id,
				status:"booked"
			}){
				id	
			}
		}
	`)
	
	req.Var("donor_id", donerID)
	req.Var("blood_bank_id", bloodBankID)
	req.Var("appointment_date", appointmentDate)
	
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("x-hasura-role", "donor")
	req.Header.Set("x-hasura-user-id", donerID)
	

	err:= graphql.Client.Run(context.Background(),req,&resp)
	if err!= nil{
		return "",err
	}

	return resp.InsertDonation.ID,nil
}