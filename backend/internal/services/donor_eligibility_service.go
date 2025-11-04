package services

import (
	"fmt"
	"time"
)

const donationCooldownDays = 90

func CalculateEligibility(lastDonation string) (string, int) {
	if lastDonation == "" {
		return "You haven't donated yet please donate first", 0
	}
	lastDate, _ := time.Parse("2006-01-02", lastDonation)
	daysPassed := int(time.Since(lastDate).Hours() / 24)
	daysLeft := donationCooldownDays - daysPassed

	if daysLeft <= 0{
		return "You can donate now",0
	}
	return fmt.Sprintf("You can Donate again in %d days.",daysLeft),daysLeft

}

