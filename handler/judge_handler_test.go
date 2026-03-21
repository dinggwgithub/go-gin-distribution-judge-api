package handler

import (
	"distribution-judge-from-db/model"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type MockJudgeService struct {
	result *model.DistributionResult
	err    error
}

func (m *MockJudgeService) Judge(req *model.JudgeRequest) (*model.DistributionResult, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.result != nil {
		return m.result, nil
	}
	return &model.DistributionResult{
		P5:               52.73,
		P50:              70.0,
		P95:              87.27,
		R1:               0.2467,
		R2:               0.2467,
		R3:               1.0,
		DistributionType: "近似对称（正态分布）",
	}, nil
}

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

func TestJudgeHandler_JudgeDistribution_Success(t *testing.T) {
	router := setupTestRouter()
	mockService := &MockJudgeService{}
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	body := `{"gender":"男","age":30,"crowd":"成年人","nutrient_name":"蛋白质"}`
	req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"code":200`)
	assert.Contains(t, w.Body.String(), `"message":"success"`)
	assert.Contains(t, w.Body.String(), `"distribution_type":"近似对称（正态分布）"`)
}

func TestJudgeHandler_JudgeDistribution_InvalidJSON(t *testing.T) {
	router := setupTestRouter()
	mockService := &MockJudgeService{}
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	body := `{invalid json}`
	req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), `"code":400`)
	assert.Contains(t, w.Body.String(), "请求参数错误")
}

func TestJudgeHandler_JudgeDistribution_MissingGender(t *testing.T) {
	router := setupTestRouter()
	mockService := &MockJudgeService{}
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	body := `{"age":30,"crowd":"成年人","nutrient_name":"蛋白质"}`
	req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), `"code":400`)
}

func TestJudgeHandler_JudgeDistribution_MissingAge(t *testing.T) {
	router := setupTestRouter()
	mockService := &MockJudgeService{}
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	body := `{"gender":"男","crowd":"成年人","nutrient_name":"蛋白质"}`
	req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), `"code":400`)
}

func TestJudgeHandler_JudgeDistribution_MissingCrowd(t *testing.T) {
	router := setupTestRouter()
	mockService := &MockJudgeService{}
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	body := `{"gender":"男","age":30,"nutrient_name":"蛋白质"}`
	req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), `"code":400`)
}

func TestJudgeHandler_JudgeDistribution_MissingNutrientName(t *testing.T) {
	router := setupTestRouter()
	mockService := &MockJudgeService{}
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	body := `{"gender":"男","age":30,"crowd":"成年人"}`
	req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), `"code":400`)
}

func TestJudgeHandler_JudgeDistribution_AgeOutOfRange_Min(t *testing.T) {
	router := setupTestRouter()
	mockService := &MockJudgeService{}
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	body := `{"gender":"男","age":0,"crowd":"成年人","nutrient_name":"蛋白质"}`
	req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), `"code":400`)
}

func TestJudgeHandler_JudgeDistribution_AgeOutOfRange_Max(t *testing.T) {
	router := setupTestRouter()
	mockService := &MockJudgeService{}
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	body := `{"gender":"男","age":150,"crowd":"成年人","nutrient_name":"蛋白质"}`
	req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), `"code":400`)
}

func TestJudgeHandler_JudgeDistribution_AgeBoundary_Min(t *testing.T) {
	router := setupTestRouter()
	mockService := &MockJudgeService{}
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	body := `{"gender":"男","age":1,"crowd":"成年人","nutrient_name":"蛋白质"}`
	req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestJudgeHandler_JudgeDistribution_AgeBoundary_Max(t *testing.T) {
	router := setupTestRouter()
	mockService := &MockJudgeService{}
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	body := `{"gender":"男","age":120,"crowd":"成年人","nutrient_name":"蛋白质"}`
	req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestJudgeHandler_JudgeDistribution_ServiceError_AverageNotFound(t *testing.T) {
	router := setupTestRouter()
	mockService := &MockJudgeService{
		err: errors.New("未找到该人群该营养素的平均摄入数据"),
	}
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	body := `{"gender":"男","age":30,"crowd":"成年人","nutrient_name":"不存在的营养素"}`
	req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), `"code":500`)
	assert.Contains(t, w.Body.String(), "未找到该人群该营养素的平均摄入数据")
}

func TestJudgeHandler_JudgeDistribution_ServiceError_VariationNotFound(t *testing.T) {
	router := setupTestRouter()
	mockService := &MockJudgeService{
		err: errors.New("缺少变异数据"),
	}
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	body := `{"gender":"男","age":30,"crowd":"成年人","nutrient_name":"蛋白质"}`
	req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"code":200`)
	assert.Contains(t, w.Body.String(), "缺少变异数据")
}

func TestJudgeHandler_JudgeDistribution_EmptyBody(t *testing.T) {
	router := setupTestRouter()
	mockService := &MockJudgeService{}
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(""))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestJudgeHandler_JudgeDistribution_AllFieldsEmpty(t *testing.T) {
	router := setupTestRouter()
	mockService := &MockJudgeService{}
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	body := `{"gender":"","age":0,"crowd":"","nutrient_name":""}`
	req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestJudgeHandler_JudgeDistribution_CustomResult(t *testing.T) {
	router := setupTestRouter()
	mockService := &MockJudgeService{
		result: &model.DistributionResult{
			P5:               30.0,
			P50:              50.0,
			P95:              80.0,
			R1:               0.4,
			R2:               0.6,
			R3:               1.5,
			DistributionType: "中度负偏态",
		},
	}
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	body := `{"gender":"女","age":25,"crowd":"成年人","nutrient_name":"维生素C"}`
	req, _ := http.NewRequest("POST", "/api/distribution/judge", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"p5":30`)
	assert.Contains(t, w.Body.String(), `"p50":50`)
	assert.Contains(t, w.Body.String(), `"distribution_type":"中度负偏态"`)
}

func TestNewJudgeHandler(t *testing.T) {
	mockService := &MockJudgeService{}
	handler := NewJudgeHandler(mockService)

	assert.NotNil(t, handler)
	assert.NotNil(t, handler.judgeService)
}
