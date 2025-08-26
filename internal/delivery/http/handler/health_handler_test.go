package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestHealthHandler_Health(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	handler := NewHealthHandler()
	
	// 等待一小段時間確保 uptime 不為零
	time.Sleep(10 * time.Millisecond)
	
	router := gin.New()
	router.GET("/health", handler.Health)
	
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	
	// Act
	router.ServeHTTP(w, req)
	
	// Assert
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	
	// 檢查回應包含期望的欄位
	assert.Equal(t, "healthy", response["status"])
	assert.Equal(t, "todolist-service", response["service"])
	assert.NotEmpty(t, response["uptime"])
	
	// 檢查 uptime 是字串格式
	uptime, ok := response["uptime"].(string)
	assert.True(t, ok)
	assert.NotEmpty(t, uptime)
}

func TestHealthHandler_Version(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	handler := NewHealthHandler()
	
	router := gin.New()
	router.GET("/version", handler.Version)
	
	req := httptest.NewRequest(http.MethodGet, "/version", nil)
	w := httptest.NewRecorder()
	
	// Act
	router.ServeHTTP(w, req)
	
	// Assert
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	
	// 檢查回應包含期望的欄位
	assert.Equal(t, "1.0.0", response["version"])
	assert.Equal(t, "todolist-service", response["service"])
	assert.Equal(t, "development", response["build_env"])
}