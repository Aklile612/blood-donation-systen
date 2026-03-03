package services

import "strings"

type HealthCheckResult struct {
	IsSafe bool
	Reason string
}

func EvaluateHealthChech(hemoglobin float64, bloodPressure, diseaseResults string) HealthCheckResult {

	if hemoglobin < 12.5 {
		return HealthCheckResult{IsSafe: false, Reason: "Low hemoglobin result"}
	}

	if strings.Contains(strings.ToLower(diseaseResults),"postive"){
		return HealthCheckResult{IsSafe: false,Reason: "Postive deseases result"}
	}
	return HealthCheckResult{IsSafe: true,Reason: "Healthy donations"}
}