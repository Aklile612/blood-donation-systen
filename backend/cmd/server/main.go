package main

import (
	"blood-donation-backend/internal/auth"
	"blood-donation-backend/internal/config"
	"blood-donation-backend/internal/cron"
	"blood-donation-backend/internal/graphql"
	"blood-donation-backend/internal/handlers"
	"blood-donation-backend/internal/handlers/admin"
	"blood-donation-backend/internal/handlers/blood_bank_staff"
	"blood-donation-backend/internal/handlers/doner"
	"fmt"
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadEnv()
	config.LoadEnv()

	cron.StartDonorElgiblityCron()
	fmt.Println("END_POINT from os.Getenv:", os.Getenv("END_POINT"))
	endpoint := string(config.LoadHasuraUrl())
	fmt.Println("Loaded END_POINT from config.ENDPoint():", endpoint)

	if endpoint == "" {
		log.Fatal("END_POINT is empty. Please check your .env and config.")
	}

	graphql.InitClient(endpoint)
	if graphql.Client == nil {
		log.Fatal("GraphQL client is still nil after InitClient")
	} else {
		fmt.Println("GraphQL client initialized correctly")
	}
	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))
	router.POST("/webhooks/send-staff-email", handlers.SendStaffEmailHandler)
	router.POST("/webhooks/transfusion", handlers.TransfusionWebhookHandler)

	router.POST("/register", handlers.RegisterDonerHandler)
	router.POST("/login", handlers.LoginDonerHandler)
	router.POST("/login/staff", handlers.StaffLoginHandler)
	
	

	authMiddleware := auth.JWTMiddleware()

	donorGroup := router.Group("/donors")
	donorGroup.Use(authMiddleware)
	{
		donorGroup.GET("/eligibility", doner.GetEligibilityHandler)
		donorGroup.POST("/book-appointment", doner.BookDonationAppointmentHandler)
	}

	staffGroup := router.Group("/staff")
	staffGroup.Use(authMiddleware)
	{
		staffGroup.POST("/change-password", handlers.StaffChangePasswordHandler)
		staffGroup.POST("/record-donation", bloodbankstaff.RecordDonationHandler)
		staffGroup.POST("/record-walkin",bloodbankstaff.RecordWalkinDonationHandler)
		staffGroup.POST("/pre-screen",bloodbankstaff.RecordPreScreenHandler)
		staffGroup.POST("/lab-results",bloodbankstaff.RecordLabResultHandler)
	}

	hospitalGroup := router.Group("/hospital")
	hospitalGroup.Use(authMiddleware)
	{
		hospitalGroup.GET("/inventory", handlers.GetInventoryHandler)
		hospitalGroup.POST("/log-transfusion", handlers.LogTransfusionHandler)
	}
	adminGroup := router.Group("/admin")
	adminGroup.Use(authMiddleware)
	{
		adminGroup.POST("/emergency-notification",admin.SendEmergencyNotificationHandler)
		adminGroup.POST("/hospitals/register", handlers.RegisterHospitalHandler)
		adminGroup.POST("/blood_bank/register", handlers.RegisterBloodBankHandler)
		adminGroup.POST("/register-staff", handlers.RegisterStaffHandler)
	}
	err := router.Run(":8080")

	if err != nil {
		log.Fatal("Failed to run the server", err)
	}
}
