package main

import (
	"bytes"
	"distribution-judge-from-db/handler"
	"distribution-judge-from-db/model"
	"distribution-judge-from-db/service"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRepository 用于集成测试的模拟仓库
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) FindAverage(gender string, age int, crowd string, nutrientName string) (*model.NutrientAverage, error) {
	args := m.Called(gender, age, crowd, nutrientName)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.NutrientAverage), args.Error(1)
}

func (m *MockRepository) FindVariation(gender string, age int, crowd string, nutrientName string) (*model.NutrientVariation, error) {
	args := m.Called(gender, age, crowd, nutrientName)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.NutrientVariation), args.Error(1)
}

func setupTestServerWithMock(mockRepo *MockRepository) *gin.Engine {
	gin.SetMode(gin.TestMode)

	judgeService := service.NewJudgeService(mockRepo)
	judgeHandler := handler.NewJudgeHandler(judgeService)

	router := gin.Default()
	router.POST("/distribution/judge", judgeHandler.JudgeDistribution)

	return router
}

func TestIntegration_JudgeDistribution_Success(t *testing.T) {
	mockRepo := &MockRepository{}
	mockRepo.On("FindAverage", "男", 30, "成年人", "蛋白质").
		Return(&model.NutrientAverage{
			Gender:       "男",
			Age:          30,
			Crowd:        "成年人",
			NutrientName: "蛋白质",
			Average:      70.0,
		}, nil)
	mockRepo.On("FindVariation", "男", 30, "成年人", "蛋白质").
		Return(&model.NutrientVariation{
			Gender:        "男",
			Age:           30,
			Crowd:         "成年人",
			NutrientName:  "蛋白质",
			VariationCoef: 0.15,
		}, nil)

	router := setupTestServerWithMock(mockRepo)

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

	// 验证返回的数据结构
	dataMap, ok := response.Data.(map[string]interface{})
	assert.True(t, ok)
	assert.Contains(t, dataMap, "p5")
	assert.Contains(t, dataMap, "p50")
	assert.Contains(t, dataMap, "p95")
	assert.Contains(t, dataMap, "distribution_type")

	mockRepo.AssertExpectations(t)
}

func TestIntegration_JudgeDistribution_InvalidRequest(t *testing.T) {
	mockRepo := &MockRepository{}
	router := setupTestServerWithMock(mockRepo)

	// 无效请求 - 缺少必填字段
	requestBody := map[string]interface{}{
		"gender": "男",
		// 缺少其他必填字段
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

func TestIntegration_JudgeDistribution_AgeOutOfRange(t *testing.T) {
	mockRepo := &MockRepository{}
	router := setupTestServerWithMock(mockRepo)

	// 年龄超出范围
	requestBody := model.JudgeRequest{
		Gender:       "男",
		Age:          150, // 超出最大范围
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}
	jsonBody, _ := json.Marshal(requestBody)

	req, _ := http.NewRequest("POST", "/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestIntegration_JudgeDistribution_EmptyRequestBody(t *testing.T) {
	mockRepo := &MockRepository{}
	router := setupTestServerWithMock(mockRepo)

	req, _ := http.NewRequest("POST", "/distribution/judge", bytes.NewBufferString("{}"))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestIntegration_JudgeDistribution_NotFoundData(t *testing.T) {
	mockRepo := &MockRepository{}
	mockRepo.On("FindAverage", "未知", 99, "未知人群", "未知营养素").
		Return(nil, errors.New("not found"))

	router := setupTestServerWithMock(mockRepo)

	// 使用不存在的数据
	requestBody := model.JudgeRequest{
		Gender:       "未知",
		Age:          99,
		Crowd:        "未知人群",
		NutrientName: "未知营养素",
	}
	jsonBody, _ := json.Marshal(requestBody)

	req, _ := http.NewRequest("POST", "/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 应该返回500错误，因为数据库中没有匹配的数据
	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 500, response.Code)
	assert.Contains(t, response.Message, "未找到")
}

func TestIntegration_JudgeDistribution_ResponseStructure(t *testing.T) {
	mockRepo := &MockRepository{}
	mockRepo.On("FindAverage", "男", 25, "成年人", "钙").
		Return(&model.NutrientAverage{
			Gender:       "男",
			Age:          25,
			Crowd:        "成年人",
			NutrientName: "钙",
			Average:      500.0,
		}, nil)
	mockRepo.On("FindVariation", "男", 25, "成年人", "钙").
		Return(&model.NutrientVariation{
			Gender:        "男",
			Age:           25,
			Crowd:         "成年人",
			NutrientName:  "钙",
			VariationCoef: 0.2,
		}, nil)

	router := setupTestServerWithMock(mockRepo)

	requestBody := model.JudgeRequest{
		Gender:       "男",
		Age:          25,
		Crowd:        "成年人",
		NutrientName: "钙",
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

	if response.Data != nil {
		dataMap, ok := response.Data.(map[string]interface{})
		assert.True(t, ok)

		// 验证所有必要字段都存在
		requiredFields := []string{"p5", "p50", "p95", "r1", "r2", "r3", "distribution_type"}
		for _, field := range requiredFields {
			assert.Contains(t, dataMap, field)
		}

		// 验证数值类型
		assert.IsType(t, float64(0), dataMap["p5"])
		assert.IsType(t, float64(0), dataMap["p50"])
		assert.IsType(t, float64(0), dataMap["p95"])
		assert.IsType(t, "", dataMap["distribution_type"])
	}

	mockRepo.AssertExpectations(t)
}
