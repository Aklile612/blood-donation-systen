package graphql

import (
	"blood-donation-backend/internal/config"
	"context"
	"log"

	"github.com/machinebox/graphql"
)

type User struct {
	ID          string `json:"id"`
	FullName    string `json:"full_name"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	FirstLogin  bool   `json:"first_login"`
}

// Insert a staff user with first_login = TRUE
func InsertStaffUser(fullName, email, hashedPassword, role string) (User, error) {
	var adminSecret= config.LoadADMINSecret()
	req := graphql.NewRequest(`
	mutation($full_name: String!, $email: String!, $password_hash: String!, $role: user_role_enum!, $first_login: Boolean!) {
		insert_users_one(object: {
			full_name: $full_name,
			email: $email,
			password_hash: $password_hash,
			role: $role,
			first_login: $first_login
		}) {
			id
			full_name
			email
			role
			first_login
		}
	}`)

	req.Var("full_name", fullName)
	req.Var("email", email)
	req.Var("password_hash", hashedPassword)
	req.Var("role", role)
	req.Var("first_login", true) 
	req.Header.Set("x-hasura-admin-secret", string(adminSecret))
	var resp struct {
		InsertUsersOne User `json:"insert_users_one"`
	}

	if err := Client.Run(context.Background(), req, &resp); err != nil {
		log.Println("InsertStaffUser error:", err)
		return User{}, err
	}

	return resp.InsertUsersOne, nil
}

// Insert into staff table (triggers Hasura event for email)
func InsertStaff(userID, staffRole,WorkplaceID string) error {
	var adminSecret= config.LoadADMINSecret()
	req := graphql.NewRequest(`
	mutation($user_id: uuid!, $staff_role: staff_role_enum!,$workplaceID:uuid!) {
		insert_staff_one(object: {
			user_id: $user_id,
			staff_role: $staff_role
			workplace_id: $workplaceID
		}) {
			id
		}
	}`)

	req.Var("user_id", userID)
	req.Var("staff_role", staffRole)
	req.Var("workplaceID", WorkplaceID)
	req.Header.Set("x-hasura-admin-secret", string(adminSecret))
	var resp interface{}
	if err := Client.Run(context.Background(), req, &resp); err != nil {
		log.Println("InsertStaff error:", err)
		return err
	}

	return nil
}
