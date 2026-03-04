package services

import "blood-donation-backend/internal/models"


func CalculateTotal(units []models.InventoryUnit) int{

	total := 0

	for _,u := range units{
		total += u.Quantity
	}

	return total
}