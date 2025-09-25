package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestRegisterDonerHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	reqBody := `{
		"full_name":"Test User",
		"email":"testuser@example.com",
		"password":"password123",
		"fayda_id":"TESTFAYDA001",
		"blood_type":"O+",
		"date_of_birth":"1995-01-01",
		"address":"Test City",
		"last_donation_date":"2025-01-01"
	}`

	req, _ := http.NewRequest("POST", "/register", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// Call the handler
	RegisterDonerHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.NewDecoder(w.Body).Decode(&resp)
	assert.NoError(t, err)

	// Basic checks
	assert.Equal(t, "OK", resp["message"])
	assert.NotNil(t, resp["token"])
	assert.NotNil(t, resp["user"])
	assert.NotNil(t, resp["doner"])

	// Check if donor is linked to user
	doner := resp["doner"].(map[string]interface{})
	user := resp["user"].(map[string]interface{})
	assert.Equal(t, user["id"], doner["user_id"])
}