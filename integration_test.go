package main

import (
	"distribution-judge-from-db/config"
	"distribution-judge-from-db/handler"
	"distribution-judge-from-db/model"
	"distribution-judge-from-db/repository"
	"distribution-judge-from-db/service"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupIntegrationTestRouter(t *testing.T) *gin.Engine {
	gin.SetMode(gin.TestMode)

	db, err := config.NewDB()
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}

	nutrientRepo := repository.NewNutrientRepository(db)
	judgeService := service.NewJudgeService(nutrientRepo)
	judgeHandler := handler.NewJudgeHandler(judgeService)

	router := gin.New()
	api := router.Group("/api")
	{
		api.POST("/distribution/judge", judgeHandler.JudgeDistribution)
	}

	return router
}

func skipIfNoDatabase(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION_TESTS") == "true" {
		t.Skip("Skipping integration tests")
	}
}

func TestIntegration_JudgeDistribution_EndToEnd(t *testing.T) {
	skipIfNoDatabase(t)

	router := setupIntegrationTestRouter(t)

	body := `{"gender":"男","age":18,"crowd":"18岁~","nutrient_name":"能量"}`
	req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 200, response.Code)

	if response.Data != nil {
		assert.NotNil(t, response.Data.P5)
		assert.NotNil(t, response.Data.P50)
		assert.NotNil(t, response.Data.P95)
		assert.NotNil(t, response.Data.DistributionType)
	}
}

func TestIntegration_JudgeDistribution_DifferentNutrients(t *testing.T) {
	skipIfNoDatabase(t)

	router := setupIntegrationTestRouter(t)

	testCases := []struct {
		name         string
		gender       string
		age          int
		crowd        string
		nutrientName string
	}{
		{"能量", "男", 18, "18岁~", "能量"},
		{"蛋白质", "男", 18, "18岁~", "蛋白质"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			body := `{"gender":"` + tc.gender + `","age":` + jsonNumber(tc.age) + `,"crowd":"` + tc.crowd + `","nutrient_name":"` + tc.nutrientName + `"}`
			req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusOK, w.Code)
		})
	}
}

func jsonNumber(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func TestIntegration_JudgeDistribution_DifferentAges(t *testing.T) {
	skipIfNoDatabase(t)

	router := setupIntegrationTestRouter(t)

	testCases := []struct {
		age   int
		crowd string
	}{
		{18, "18岁~"},
		{30, "30岁~"},
	}

	for _, tc := range testCases {
		t.Run(tc.crowd, func(t *testing.T) {
			body := `{"gender":"男","age":` + jsonNumber(tc.age) + `,"crowd":"` + tc.crowd + `","nutrient_name":"能量"}`
			req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusOK, w.Code)
		})
	}
}

func TestIntegration_JudgeDistribution_DifferentGenders(t *testing.T) {
	skipIfNoDatabase(t)

	router := setupIntegrationTestRouter(t)

	testCases := []struct {
		gender string
	}{
		{"男"},
		{"女"},
	}

	for _, tc := range testCases {
		t.Run(tc.gender, func(t *testing.T) {
			body := `{"gender":"` + tc.gender + `","age":18,"crowd":"18岁~","nutrient_name":"能量"}`
			req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusOK, w.Code)
		})
	}
}

func TestIntegration_JudgeDistribution_InvalidRequest(t *testing.T) {
	skipIfNoDatabase(t)

	router := setupIntegrationTestRouter(t)

	body := `{"gender":"","age":0,"crowd":"","nutrient_name":""}`
	req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestIntegration_JudgeDistribution_NonExistentNutrient(t *testing.T) {
	skipIfNoDatabase(t)

	router := setupIntegrationTestRouter(t)

	body := `{"gender":"男","age":18,"crowd":"18岁~","nutrient_name":"不存在的营养素12345"}`
	req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestIntegration_JudgeDistribution_CompleteFlow(t *testing.T) {
	skipIfNoDatabase(t)

	router := setupIntegrationTestRouter(t)

	body := `{"gender":"男","age":18,"crowd":"18岁~","nutrient_name":"能量"}`
	req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 200, response.Code)

	if response.Data != nil {
		assert.GreaterOrEqual(t, response.Data.P5, 0.0)
		assert.Greater(t, response.Data.P50, 0.0)
		assert.GreaterOrEqual(t, response.Data.P95, response.Data.P50)
		assert.GreaterOrEqual(t, response.Data.R1, 0.0)
		assert.GreaterOrEqual(t, response.Data.R2, 0.0)
		assert.GreaterOrEqual(t, response.Data.R3, 0.0)
		assert.NotEmpty(t, response.Data.DistributionType)

		validTypes := []string{
			"高度正偏态",
			"中度正偏态",
			"轻度正偏态",
			"近似对称（正态分布）",
			"轻度负偏态",
			"中度负偏态",
			"高度负偏态",
		}
		assert.Contains(t, validTypes, response.Data.DistributionType)
	}
}

func TestIntegration_DatabaseConnection(t *testing.T) {
	skipIfNoDatabase(t)

	db, err := config.NewDB()
	assert.NoError(t, err)
	assert.NotNil(t, db)

	sqlDB, err := db.DB()
	assert.NoError(t, err)
	assert.NotNil(t, sqlDB)

	err = sqlDB.Ping()
	assert.NoError(t, err)

	sqlDB.Close()
}

func TestIntegration_Repository_FindAverage(t *testing.T) {
	skipIfNoDatabase(t)

	db, err := config.NewDB()
	assert.NoError(t, err)

	repo := repository.NewNutrientRepository(db)

	result, err := repo.FindAverage("女", 11, "11岁~", "硫胺素")

	if err == nil {
		assert.NotNil(t, result)
		assert.Equal(t, "女", result.Gender)
		assert.Equal(t, 11, result.Age)
		assert.Equal(t, "11岁~", result.Crowd)
		assert.Equal(t, "硫胺素", result.NutrientName)
		assert.Greater(t, result.NationalTotal, float64(0))
	}
}

func TestIntegration_Repository_FindVariation(t *testing.T) {
	skipIfNoDatabase(t)

	db, err := config.NewDB()
	assert.NoError(t, err)

	repo := repository.NewNutrientRepository(db)

	result, err := repo.FindVariation("男", 18, "18岁~", "能量")

	if err == nil {
		assert.NotNil(t, result)
		assert.Equal(t, "男", result.Gender)
		assert.Equal(t, 18, result.Age)
		assert.Equal(t, "能量", result.NutrientName)
		assert.GreaterOrEqual(t, result.CvValue, float64(0))
	}
}

func TestIntegration_Service_Judge(t *testing.T) {
	skipIfNoDatabase(t)

	db, err := config.NewDB()
	assert.NoError(t, err)

	repo := repository.NewNutrientRepository(db)
	svc := service.NewJudgeService(repo)

	req := &model.JudgeRequest{
		Gender:       "男",
		Age:          4,
		Crowd:        "4~6岁",
		NutrientName: "蛋白质",
	}

	result, err := svc.Judge(req)

	if err == nil {
		assert.NotNil(t, result)
		assert.GreaterOrEqual(t, result.P5, float64(0))
		assert.Greater(t, result.P50, float64(0))
		assert.GreaterOrEqual(t, result.P95, result.P50)
		assert.NotEmpty(t, result.DistributionType)
	}
}

func BenchmarkIntegration_JudgeDistribution(b *testing.B) {
	if os.Getenv("SKIP_INTEGRATION_TESTS") == "true" {
		b.Skip("Skipping integration benchmarks")
	}

	gin.SetMode(gin.TestMode)

	db, err := config.NewDB()
	if err != nil {
		b.Fatalf("Failed to connect to database: %v", err)
	}

	nutrientRepo := repository.NewNutrientRepository(db)
	judgeService := service.NewJudgeService(nutrientRepo)
	judgeHandler := handler.NewJudgeHandler(judgeService)

	router := gin.New()
	api := router.Group("/api")
	{
		api.POST("/distribution/judge", judgeHandler.JudgeDistribution)
	}

	body := `{"gender":"男","age":18,"crowd":"18岁~","nutrient_name":"能量"}`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
	}
}
