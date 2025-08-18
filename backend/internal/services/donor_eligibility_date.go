package services

import "blood-donation-backend/internal/graphql/donor"

func CheckEligibility(donorID, token string) (bool, string) {

	lastDonationDate, err := donor.GetLastDonationDate(donorID,token)

	if err != nil{
		return false,`Error fetching last donation date `
	}
	message,dayLeft:= CalculateEligibility(lastDonationDate)
	isEligible := dayLeft <= 0
	return isEligible,message
}

func AdminCheckEligibility(donorID string) (bool, string) {
    lastDonationDate, err := donor.AdminGetLastDonationDate(donorID)

    if err != nil {
        return false, `Error fetching last donation date`
    }
    
    message, dayLeft := CalculateEligibility(lastDonationDate)
    isEligible := dayLeft <= 0
    
    return isEligible, message
}