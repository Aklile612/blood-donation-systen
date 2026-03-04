package services

import (
	"blood-donation-backend/internal/graphql"
	"blood-donation-backend/internal/graphql/hospitals"
	"context"
	"errors"

	hasura "github.com/machinebox/graphql"
)


type RequestResult struct{
	RequestID string  `json:"request_id"`
	Status string  	`json:"status"`
	Message string  `json:"message"`
}

func ProcessBloodRequest(hospitalID,bloodType string,quantity int,token string)(*RequestResult,error){
	requestID,err:= hospitals.InsertBloodRequest(hospitalID,bloodType,quantity,token)

	if err != nil{
		return nil,err
	}

	units,err := hospitals.FetchAvailableUnits(bloodType,token)
	if err != nil{
		return nil,err
	}

	totalAvaliable:= CalculateTotal(units)

	if totalAvaliable < quantity {
		return &RequestResult{
			RequestID: requestID,
			Status: "pending",
			Message: "Not enough blood avilable",
		},nil
	}

	remaining := quantity

	for _,unit := range units{
		if remaining <= 0 {
			break
		}
		deduct := unit.Quantity

		if deduct > remaining{
			deduct = remaining
		}

		err := hospitals.DeductInventoryUnit(unit.ID,deduct,token)
		if err != nil{
			return nil,errors.New("failed to deduct inventory")
		}
		remaining -= deduct
	}

	err = hospitals.UpdateRequestStatus(requestID,"fullfilled",token)

	if err != nil{
		return nil,err
	}

	return &RequestResult{
		RequestID: requestID,
		Status: "fullfilled",
		Message: "Blood request fullfilled successfully",
	},nil
}

func NotifyDonorBloodUsed(donorUserID, token string) error {
	
	req := hasura.NewRequest(`
		mutation($userId: uuid!, $msg: String!, $type: String!) {
			insert_notifications_one(object: {
				user_id: $userId,
				content: $msg,
				type: $type
			}) {
				id
			}
		}
	`)
	
	req.Var("userId", donorUserID)
	req.Var("msg", "Your donated blood has helped save a life ❤️")
	req.Var("type", "TRANSFUSION_UPDATE")
	
	
	req.Header.Set("Authorization", token)
	req.Header.Set("x-hasura-admin-secret", token)

	return graphql.Client.Run(context.Background(), req, nil)
}