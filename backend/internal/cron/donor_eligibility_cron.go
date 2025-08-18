package cron

import (
	"blood-donation-backend/internal/graphql"
	"blood-donation-backend/internal/graphql/donor"
	"blood-donation-backend/internal/handlers"
	"blood-donation-backend/internal/services"
	"log"

	"github.com/robfig/cron/v3"
)




func StartDonorEligibilityCron(){
	c:= cron.New()

	c.AddFunc("0 9 */2 * *",func ()  {
		log.Println("Running donor elgiblity cron...")

		donors,err:= donor.GetAllDonerUserIDs()
		if err != nil{
			log.Println("error fetching donors:",err)
			return
		}

		for _,donor:= range donors{
			donorData,err := graphql.GetDonorByID(donor.UserID)

			if err != nil{
				continue
			}
			if donorData.ID== ""{
				continue
			}

			isEligible,message := services.AdminCheckEligibility(donorData.ID)

			if isEligible{
				emailBody:= `
					<h2>Hello donor </h2>
					<p>` + message + `</p> 
					<p>You are now eligible to donate blood again.</p>
				`
				err := handlers.SendEmail(donor.Email,"You Can Donate Blood Again 🩸",emailBody)

				if err != nil{
					log.Println("Email failed",err)
				}
			}
		}
	})
	c.Start()
}