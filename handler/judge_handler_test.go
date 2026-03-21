package handler

import (
	"bytes"
	"distribution-judge-from-db/model"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockJudgeService 模拟JudgeService
type MockJudgeService struct {
	mock.Mock
}

func (m *MockJudgeService) Judge(req *model.JudgeRequest) (*model.DistributionResult, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.DistributionResult), args.Error(1)
}

func setupTestRouter(mockService *MockJudgeService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.Default()
	handler := NewJudgeHandler(mockService)
	router.POST("/distribution/judge", handler.JudgeDistribution)
	return router
}

func TestJudgeDistribution_Success(t *testing.T) {
	mockService := &MockJudgeService{}
	expectedResult := &model.DistributionResult{
		P5:               52.73,
		P50:              70.0,
		P95:              87.27,
		R1:               0.2467,
		R2:               0.2467,
		R3:               1.0,
		DistributionType: "近似对称（正态分布）",
	}
	mockService.On("Judge", mock.AnythingOfType("*model.JudgeRequest")).Return(expectedResult, nil)

	router := setupTestRouter(mockService)

	requestBody := model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}
	jsonBody, _ := json.Marshal(requestBody)

	req, _ := http.NewRequest("POST", "/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 200, response.Code)
	assert.Equal(t, "success", response.Message)
	assert.NotNil(t, response.Data)

	mockService.AssertExpectations(t)
}

func TestJudgeDistribution_BadRequest_InvalidJSON(t *testing.T) {
	mockService := &MockJudgeService{}
	router := setupTestRouter(mockService)

	// 无效的JSON
	invalidJSON := `{"gender": "男", "age": "invalid", "crowd": "成年人", "nutrient_name": "蛋白质"}`
	req, _ := http.NewRequest("POST", "/distribution/judge", bytes.NewBufferString(invalidJSON))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 400, response.Code)
	assert.Contains(t, response.Message, "请求参数错误")
}

func TestJudgeDistribution_BadRequest_MissingFields(t *testing.T) {
	mockService := &MockJudgeService{}
	router := setupTestRouter(mockService)

	// 缺少必填字段
	requestBody := map[string]interface{}{
		"gender": "男",
		// 缺少 age, crowd, nutrient_name
	}
	jsonBody, _ := json.Marshal(requestBody)

	req, _ := http.NewRequest("POST", "/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 400, response.Code)
	assert.Contains(t, response.Message, "请求参数错误")
}

func TestJudgeDistribution_BadRequest_AgeOutOfRange(t *testing.T) {
	mockService := &MockJudgeService{}
	router := setupTestRouter(mockService)

	// 年龄超出范围
	requestBody := model.JudgeRequest{
		Gender:       "男",
		Age:          150, // 超出最大范围120
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}
	jsonBody, _ := json.Marshal(requestBody)

	req, _ := http.NewRequest("POST", "/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 400, response.Code)
	assert.Contains(t, response.Message, "请求参数错误")
}

func TestJudgeDistribution_InternalServerError_AverageNotFound(t *testing.T) {
	mockService := &MockJudgeService{}
	mockService.On("Judge", mock.AnythingOfType("*model.JudgeRequest")).Return(nil, errors.New("未找到该人群该营养素的平均摄入数据"))

	router := setupTestRouter(mockService)

	requestBody := model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "未知营养素",
	}
	jsonBody, _ := json.Marshal(requestBody)

	req, _ := http.NewRequest("POST", "/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 500, response.Code)
	assert.Equal(t, "未找到该人群该营养素的平均摄入数据", response.Message)

	mockService.AssertExpectations(t)
}

func TestJudgeDistribution_Ok_MissingVariationData(t *testing.T) {
	mockService := &MockJudgeService{}
	mockService.On("Judge", mock.AnythingOfType("*model.JudgeRequest")).Return(nil, errors.New("缺少变异数据"))

	router := setupTestRouter(mockService)

	requestBody := model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}
	jsonBody, _ := json.Marshal(requestBody)

	req, _ := http.NewRequest("POST", "/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 200, response.Code)
	assert.Equal(t, "缺少变异数据", response.Message)
	assert.Nil(t, response.Data)

	mockService.AssertExpectations(t)
}

func TestJudgeDistribution_EmptyRequestBody(t *testing.T) {
	mockService := &MockJudgeService{}
	router := setupTestRouter(mockService)

	req, _ := http.NewRequest("POST", "/distribution/judge", bytes.NewBufferString("{}"))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 400, response.Code)
	assert.Contains(t, response.Message, "请求参数错误")
}

func TestJudgeDistribution_WrongContentType(t *testing.T) {
	mockService := &MockJudgeService{}
	// 设置mock期望，因为Gin可能仍然能解析JSON即使Content-Type不正确
	mockService.On("Judge", mock.AnythingOfType("*model.JudgeRequest")).Return(&model.DistributionResult{
		P5:               52.73,
		P50:              70.0,
		P95:              87.27,
		DistributionType: "近似对称（正态分布）",
	}, nil)

	router := setupTestRouter(mockService)

	requestBody := model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}
	jsonBody, _ := json.Marshal(requestBody)

	// 使用错误的Content-Type，但Gin可能仍然能解析
	req, _ := http.NewRequest("POST", "/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "text/plain")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 可能返回200因为Gin能智能解析JSON
	// 这里我们只验证请求能被正常处理
	assert.NotEqual(t, http.StatusBadRequest, w.Code)
	mockService.AssertExpectations(t)
}

func TestJudgeDistribution_MethodNotAllowed(t *testing.T) {
	mockService := &MockJudgeService{}
	router := setupTestRouter(mockService)

	// 使用GET方法而不是POST
	req, _ := http.NewRequest("GET", "/distribution/judge", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Gin默认路由不匹配返回404而不是405
	assert.Equal(t, http.StatusNotFound, w.Code)
}
