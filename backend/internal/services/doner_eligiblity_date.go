package services

import "blood-donation-backend/internal/graphql/doner"

func CheckEligiblity(donerID, token string) (bool, string) {

	lastDonationDate, err := doner.GetLastDonationDate(donerID,token)

	if err != nil{
		return false,`Error fetching last donation date `
	}
	message,dayLeft:= CalculateEligibility(lastDonationDate)
	isEligible := dayLeft <= 0
	return isEligible,message
}

func AdminCheckEligiblity(donerID string) (bool, string) {
    lastDonationDate, err := doner.AdminGetLastDonationDate(donerID)

    if err != nil {
        return false, `Error fetching last donation date`
    }
    
    message, dayLeft := CalculateEligibility(lastDonationDate)
    isEligible := dayLeft <= 0
    
    return isEligible, message
}