package services

import (
	"blood-donation-backend/internal/graphql/hospitals"
	"errors"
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