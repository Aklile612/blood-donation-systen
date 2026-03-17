package graphql

import (
	"blood-donation-backend/internal/config"
	"blood-donation-backend/internal/models"
	"context"
	"fmt"
	"time"

	hasura "github.com/machinebox/graphql"
)

func InsertUser(fullName, email, password, role string, phoneNumber string) (models.User,error){
        var adminSecret= config.LoadADMINSecret()
        isApproved := false
        if role == "donor" {
                isApproved = true
        }
        req:= hasura.NewRequest(`
                mutation($full_name:String!,$email:String!,$password:String!,$role:user_role_enum!,$is_approved:Boolean!, $phone_number:String){
                        insert_users_one(object:{
                                full_name:$full_name,
                                email:$email,
                                password_hash:$password,
                                role:$role
                                is_approved:$is_approved
                                phone_number:$phone_number
                        }){
                                id
                                full_name
                                email
                                role
                                phone_number
                                is_approved
                        }
                }
        `)

        req.Var("full_name",fullName)
        req.Var("email",email)
        req.Var("password",password)
        req.Var("role",role)
        req.Var("is_approved", isApproved)
        req.Var("phone_number", phoneNumber)
        req.Header.Set("x-hasura-admin-secret",string(adminSecret))

        var resp struct{
		InsertUser models.User	`json:"insert_users_one"`
	}

	err:= Client.Run(context.Background(),req,&resp)
	if err!= nil{
		return models.User{},err
	}
	return resp.InsertUser,err
}

func InserDoner(userID, faydaID, bloodType, dob, address, lastDonation string) (models.Donor, error) {
	adminSecret := config.LoadADMINSecret()

	dobTime, err := time.Parse("2006-01-02", dob)
	if err != nil {
		return models.Donor{}, fmt.Errorf("invalid dob format: %w", err)
	}

	var lastDonationTime *time.Time
	if lastDonation != "" {
		t, err := time.Parse("2006-01-02", lastDonation)
		if err != nil {
			return models.Donor{}, fmt.Errorf("invalid last_donation_date format: %w", err)
		}
		lastDonationTime = &t
	}

	req := hasura.NewRequest(`
		mutation(
			$user_id: uuid!,
			$fayda_id: String!,
			$blood_type: String!,
			$date_of_birth: date!,
			$address: String,
			$last_donation_date: date
		) {
			insert_donors_one(object: {
				user_id: $user_id,
				fayda_id: $fayda_id,
				blood_type: $blood_type,
				date_of_birth: $date_of_birth,
				address: $address,
				last_donation_date: $last_donation_date
			}) {
				id
				user_id
				fayda_id
				blood_type
				date_of_birth
				address
				last_donation_date
			}
		}
	`)

	req.Var("user_id", userID)
	req.Var("fayda_id", faydaID)
	req.Var("blood_type", bloodType)
	req.Var("date_of_birth", dobTime) // send as string
	req.Var("address", address)
	req.Var("last_donation_date", lastDonationTime)

	req.Header.Set("x-hasura-admin-secret", string(adminSecret))

	var resp struct {
		InserDoner models.Donor `json:"insert_donors_one"`
	}

	err = Client.Run(context.Background(), req, &resp)
	if err != nil {
		return models.Donor{}, err
	}

	return resp.InserDoner, nil
}