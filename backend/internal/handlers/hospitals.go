package handlers

import (
	"blood-donation-backend/internal/config"
	"blood-donation-backend/internal/graphql"
	"blood-donation-backend/internal/graphql/hospitals"
	"blood-donation-backend/internal/services"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func GetInventoryHandler(c *gin.Context) {
	role := c.GetString("role")
	authHeader := c.GetHeader("Authorization")

	if role != "hospital_staff" && role != "blood_bank_staff" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only authorized staff can view inventory"})
		return
	}

	bloodTypeFilter := c.Query("blood_type")
	bloodTypeFilter = strings.ReplaceAll(bloodTypeFilter, " ", "+")

	grouped, err := hospitals.GetGroupedInventory(bloodTypeFilter, authHeader)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch inventory", "detail": err.Error()})
		return
	}

	c.JSON(http.StatusOK, grouped)
}

type LogTransfusionRequest struct {
	BloodInventoryID string `json:"blood_inventory_id" binding:"required"`
	RequestID        string `json:"request_id" binding:"required"`
}

func LogTransfusionHandler(c *gin.Context) {
	role := c.GetString("role")
	workplaceID := c.GetString("workplaceID")
	authHeader := c.GetHeader("Authorization")

	if role != "hospital_staff" || workplaceID == "" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only authorized hospital staff can access this"})
		return
	}

	var req LogTransfusionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "msg": err.Error()})
		return
	}

	err := hospitals.InsertTransfusion(req.BloodInventoryID, workplaceID, authHeader)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to insert transfusion log", "detail": err.Error()})
		return
	}

	err = hospitals.UpdateRequestStatus(req.RequestID, "fulfilled", authHeader)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update blood request status", "detail": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Transfusion logged successfully and blood request marked as fulfilled.",
	})
}

type HasuraEventPayload struct {
	Event struct {
		Data struct {
			New struct {
				BloodInventoryID string `json:"blood_inventory_id"`
			} `json:"new"`
		} `json:"data"`
	} `json:"event"`
}

func TransfusionWebhookHandler(c *gin.Context) {

	adminSecret := config.LoadADMINSecret()

	var payload HasuraEventPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid webhook payload"})
		return
	}

	inventoryID := payload.Event.Data.New.BloodInventoryID
	if inventoryID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "blood_inventory_id is missing"})
		return
	}

	token := string(adminSecret)
	donorUserID, err := hospitals.GetDonorIDFromInventory(inventoryID, token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to look up donor", "detail": err.Error()})
		return
	}

	if donorUserID == "" {
		c.JSON(http.StatusOK, gin.H{"message": "No related donor user found."})
		return
	}

	err = services.NotifyDonorBloodUsed(donorUserID, token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to notify donor", "detail": err.Error()})
		return
	}

	user, err := graphql.GetUserByID(donorUserID)
	if err == nil && user.Email != "" {
		subject := "Your Donated Blood Saved a Life ❤️"
		body := fmt.Sprintf(`
			<!DOCTYPE html>
			<html>
			<body style="margin:0; padding:0; background-color:#f4f6f8; font-family: Arial, sans-serif;">

			<table align="center" width="100%%" cellpadding="0" cellspacing="0" style="padding:20px 0;">
				<tr>
				<td align="center">
					
					<table width="600" cellpadding="0" cellspacing="0" style="background:#ffffff; border-radius:8px; overflow:hidden;">
					
					<tr>
						<td style="background:#d62828; padding:30px; text-align:center; color:#ffffff;">
						<h1 style="margin:0; font-size:24px;">Blood Donation Update</h1>
						</td>
					</tr>

					<tr>
						<td style="padding:40px 30px; color:#333333;">
						<p style="font-size:16px;">Hello <strong>%s</strong>,</p>

						<p style="font-size:15px; line-height:1.6;">
							We’re happy to inform you that the blood you donated was 
							<strong style="color:#d62828;">successfully transfused</strong> to a patient in need.
						</p>

						<p style="font-size:15px; line-height:1.6;">
							Because of you, someone received a second chance at life.
							Your kindness and generosity truly make a difference.
						</p>

						<table width="100%%" style="margin:25px 0; background:#fef2f2; border-left:4px solid #e63946; padding:15px;">
							<tr>
							<td style="font-size:14px; color:#555;">
								Your donation saved a life.<br/>
								Thank you for being a hero.
							</td>
							</tr>
						</table>

						<hr style="border:none; border-top:1px solid #eee; margin:30px 0;">

						<p style="font-size:14px; color:#555; line-height:1.6;">
							When you are eligible to donate again, we would be honored to have you continue saving lives.
						</p>

						<a href="https://yourdomain.com/donate"
						style="display:inline-block; margin-top:10px; padding:12px 25px; background:#e63946; color:#ffffff; text-decoration:none; border-radius:5px; font-weight:bold;">
						Schedule Your Next Donation
						</a>

						<br/><br/>

						<p style="font-size:15px;">
							With heartfelt gratitude,<br/>
							<strong>Blood Donation System Team</strong>
						</p>
						</td>
					</tr>

					<tr>
						<td style="background:#f4f6f8; padding:20px; text-align:center; font-size:12px; color:#888;">
						© 2026 Blood Donation System
						</td>
					</tr>

					</table>

				</td>
				</tr>
			</table>

			</body>
			</html>
			`, user.FullName)

		_ = SendEmail(user.Email, subject, body)
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Donor context notified via DB and Email"})
}
