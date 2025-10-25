package graphql

import (
	"blood-donation-backend/internal/config"
	"blood-donation-backend/internal/models"
	"context"

	hasura "github.com/machinebox/graphql"
)

func GetUserByEmail(email string) (models.User,error){
	var adminSecret= config.LoadADMINSecret()

	req:= hasura.NewRequest(`
		query($email:String!){
			users(where:{email:{_eq: $email}}) {
				id
				full_name
				email
				password_hash
				role
				first_login
			}
		}
	`)
	req.Var("email",email)
	req.Header.Set("x-hasura-admin-secret", string(adminSecret))
	var resp struct{
		Users []models.User 	`json:"users"` 
	}

	err:=Client.Run(context.Background(),req,&resp)
	if err!=nil{
		return models.User{},nil
	}
	if len(resp.Users) == 0 {
        return models.User{}, nil // return empty user if not found
    }
	return resp.Users[0],nil
}

func GetUserByID(ID string) (models.User, error) {
    var adminSecret = config.LoadADMINSecret()

    req := hasura.NewRequest(`
        query($ID: uuid!) {
            users(where: {id: {_eq: $ID}}) {
                id
                full_name
                email
                password_hash
                role
            }
        }
    `)

    req.Var("ID", ID)
    req.Header.Set("x-hasura-admin-secret", string(adminSecret))

    var resp struct {
        Users []models.User `json:"users"`
    }

    err := Client.Run(context.Background(), req, &resp)
    if err != nil {
        return models.User{}, err
    }

    if len(resp.Users) == 0 {
        return models.User{}, nil // no match
    }

    return resp.Users[0], nil
}



func GetDonerByID(userID  string)(models.Donor,error){
	var adminSecret=config.LoadADMINSecret()

	req:= hasura.NewRequest(`
		query($id: uuid!) {
			donors(where: {user_id: {_eq: $id}}) {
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
	req.Var("id",userID)
	req.Header.Set("x-hasura-admin-secret", string(adminSecret))

	var resp struct{
		Doners  []models.Donor  `json:"donors"`
	}

	err:= Client.Run(context.Background(),req,&resp)

	if err!= nil{
		return models.Donor{},err
	}
	if len(resp.Doners) == 0 {
        return models.Donor{}, nil // return empty donor if not found
    }

	return resp.Doners[0],nil
}

func GetStaffWorkplace(userID string) (string, error) {
	var adminSecret= config.LoadADMINSecret()
	var resp struct {
		Staff []struct {
			WorkplaceID string `json:"workplace_id"`
		} `json:"staff"`
	}

	req := hasura.NewRequest(`
		query($userID: uuid!) {
			staff(where: {user_id: {_eq: $userID}}) {
				workplace_id
			}
		}
	`)
	req.Var("userID", userID)
	req.Header.Set("x-hasura-admin-secret", string(adminSecret))

	err := Client.Run(context.Background(), req, &resp)
	if err != nil {
		return "", err
	}

	if len(resp.Staff) == 0 {
		return "", nil
	}

	return resp.Staff[0].WorkplaceID, nil
}
