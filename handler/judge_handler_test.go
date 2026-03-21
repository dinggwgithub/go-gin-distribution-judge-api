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

// MockJudgeService 用于测试的模拟服务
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

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

// TestJudgeDistribution_Success 测试成功的请求处理
func TestJudgeDistribution_Success(t *testing.T) {
	router := setupTestRouter()
	mockService := new(MockJudgeService)
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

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

	reqBody := model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 200, response.Code)
	assert.Equal(t, "success", response.Message)

	// 验证返回的数据
	resultData, _ := json.Marshal(response.Data)
	var result model.DistributionResult
	json.Unmarshal(resultData, &result)
	assert.Equal(t, expectedResult.P5, result.P5)
	assert.Equal(t, expectedResult.P50, result.P50)
	assert.Equal(t, expectedResult.P95, result.P95)
	assert.Equal(t, expectedResult.DistributionType, result.DistributionType)

	mockService.AssertExpectations(t)
}

// TestJudgeDistribution_MissingGender 测试缺少性别参数
func TestJudgeDistribution_MissingGender(t *testing.T) {
	router := setupTestRouter()
	mockService := new(MockJudgeService)
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	// 缺少 gender 字段
	reqBody := map[string]interface{}{
		"age":           30,
		"crowd":         "成年人",
		"nutrient_name": "蛋白质",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 400, response.Code)
	assert.Contains(t, response.Message, "请求参数错误")
}

// TestJudgeDistribution_MissingAge 测试缺少年龄参数
func TestJudgeDistribution_MissingAge(t *testing.T) {
	router := setupTestRouter()
	mockService := new(MockJudgeService)
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	// 缺少 age 字段
	reqBody := map[string]interface{}{
		"gender":        "男",
		"crowd":         "成年人",
		"nutrient_name": "蛋白质",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 400, response.Code)
	assert.Contains(t, response.Message, "请求参数错误")
}

// TestJudgeDistribution_MissingCrowd 测试缺少人群参数
func TestJudgeDistribution_MissingCrowd(t *testing.T) {
	router := setupTestRouter()
	mockService := new(MockJudgeService)
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	// 缺少 crowd 字段
	reqBody := map[string]interface{}{
		"gender":        "男",
		"age":           30,
		"nutrient_name": "蛋白质",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 400, response.Code)
	assert.Contains(t, response.Message, "请求参数错误")
}

// TestJudgeDistribution_MissingNutrientName 测试缺少营养素名称参数
func TestJudgeDistribution_MissingNutrientName(t *testing.T) {
	router := setupTestRouter()
	mockService := new(MockJudgeService)
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	// 缺少 nutrient_name 字段
	reqBody := map[string]interface{}{
		"gender": "男",
		"age":    30,
		"crowd":  "成年人",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 400, response.Code)
	assert.Contains(t, response.Message, "请求参数错误")
}

// TestJudgeDistribution_InvalidAgeTooSmall 测试年龄过小
func TestJudgeDistribution_InvalidAgeTooSmall(t *testing.T) {
	router := setupTestRouter()
	mockService := new(MockJudgeService)
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	reqBody := model.JudgeRequest{
		Gender:       "男",
		Age:          0, // 小于最小值1
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 400, response.Code)
	assert.Contains(t, response.Message, "请求参数错误")
}

// TestJudgeDistribution_InvalidAgeTooLarge 测试年龄过大
func TestJudgeDistribution_InvalidAgeTooLarge(t *testing.T) {
	router := setupTestRouter()
	mockService := new(MockJudgeService)
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	reqBody := model.JudgeRequest{
		Gender:       "男",
		Age:          150, // 大于最大值120
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 400, response.Code)
	assert.Contains(t, response.Message, "请求参数错误")
}

// TestJudgeDistribution_InvalidJSON 测试无效的JSON格式
func TestJudgeDistribution_InvalidJSON(t *testing.T) {
	router := setupTestRouter()
	mockService := new(MockJudgeService)
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	// 无效的JSON
	invalidJSON := `{"gender": "男", "age": "invalid", "crowd": "成年人", "nutrient_name": "蛋白质"}`

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBufferString(invalidJSON))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 400, response.Code)
	assert.Contains(t, response.Message, "请求参数错误")
}

// TestJudgeDistribution_EmptyBody 测试空请求体
func TestJudgeDistribution_EmptyBody(t *testing.T) {
	router := setupTestRouter()
	mockService := new(MockJudgeService)
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBufferString(""))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 400, response.Code)
}

// TestJudgeDistribution_ServiceError_AverageNotFound 测试服务层返回平均数据未找到错误
func TestJudgeDistribution_ServiceError_AverageNotFound(t *testing.T) {
	router := setupTestRouter()
	mockService := new(MockJudgeService)
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	mockService.On("Judge", mock.AnythingOfType("*model.JudgeRequest")).
		Return(nil, errors.New("未找到该人群该营养素的平均摄入数据"))

	reqBody := model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "不存在的人群",
		NutrientName: "不存在的营养素",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 500, response.Code)
	assert.Contains(t, response.Message, "未找到该人群该营养素的平均摄入数据")

	mockService.AssertExpectations(t)
}

// TestJudgeDistribution_ServiceError_MissingVariation 测试服务层返回缺少变异数据错误
func TestJudgeDistribution_ServiceError_MissingVariation(t *testing.T) {
	router := setupTestRouter()
	mockService := new(MockJudgeService)
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	mockService.On("Judge", mock.AnythingOfType("*model.JudgeRequest")).
		Return(nil, errors.New("缺少变异数据"))

	reqBody := model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	// 根据 handler 代码，缺少变异数据返回 200 状态码
	assert.Equal(t, http.StatusOK, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 200, response.Code)
	assert.Equal(t, "缺少变异数据", response.Message)

	mockService.AssertExpectations(t)
}

// TestJudgeDistribution_ServiceError_Generic 测试服务层返回通用错误
func TestJudgeDistribution_ServiceError_Generic(t *testing.T) {
	router := setupTestRouter()
	mockService := new(MockJudgeService)
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	mockService.On("Judge", mock.AnythingOfType("*model.JudgeRequest")).
		Return(nil, errors.New("数据库连接失败"))

	reqBody := model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 500, response.Code)
	assert.Contains(t, response.Message, "数据库连接失败")

	mockService.AssertExpectations(t)
}

// TestJudgeDistribution_ValidAgeBoundary_Min 测试年龄边界值 - 最小值
func TestJudgeDistribution_ValidAgeBoundary_Min(t *testing.T) {
	router := setupTestRouter()
	mockService := new(MockJudgeService)
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	expectedResult := &model.DistributionResult{
		P5:               50.0,
		P50:              70.0,
		P95:              90.0,
		R1:               0.2857,
		R2:               0.2857,
		R3:               1.0,
		DistributionType: "近似对称（正态分布）",
	}

	mockService.On("Judge", mock.AnythingOfType("*model.JudgeRequest")).Return(expectedResult, nil)

	reqBody := model.JudgeRequest{
		Gender:       "男",
		Age:          1, // 最小有效值
		Crowd:        "婴幼儿",
		NutrientName: "蛋白质",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 200, response.Code)

	mockService.AssertExpectations(t)
}

// TestJudgeDistribution_ValidAgeBoundary_Max 测试年龄边界值 - 最大值
func TestJudgeDistribution_ValidAgeBoundary_Max(t *testing.T) {
	router := setupTestRouter()
	mockService := new(MockJudgeService)
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	expectedResult := &model.DistributionResult{
		P5:               50.0,
		P50:              70.0,
		P95:              90.0,
		R1:               0.2857,
		R2:               0.2857,
		R3:               1.0,
		DistributionType: "近似对称（正态分布）",
	}

	mockService.On("Judge", mock.AnythingOfType("*model.JudgeRequest")).Return(expectedResult, nil)

	reqBody := model.JudgeRequest{
		Gender:       "女",
		Age:          120, // 最大有效值
		Crowd:        "老年人",
		NutrientName: "钙",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 200, response.Code)

	mockService.AssertExpectations(t)
}

// TestJudgeDistribution_DifferentCrowdTypes 测试不同人群类型
func TestJudgeDistribution_DifferentCrowdTypes(t *testing.T) {
	testCases := []struct {
		name         string
		gender       string
		age          int
		crowd        string
		nutrientName string
	}{
		{"儿童", "男", 5, "儿童", "蛋白质"},
		{"青少年", "女", 15, "青少年", "钙"},
		{"成年人", "男", 30, "成年人", "铁"},
		{"孕妇", "女", 28, "孕妇", "叶酸"},
		{"老年人", "男", 70, "老年人", "维生素D"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			router := setupTestRouter()
			mockService := new(MockJudgeService)
			handler := NewJudgeHandler(mockService)

			router.POST("/api/distribution/judge", handler.JudgeDistribution)

			expectedResult := &model.DistributionResult{
				P5:               50.0,
				P50:              70.0,
				P95:              90.0,
				R1:               0.2857,
				R2:               0.2857,
				R3:               1.0,
				DistributionType: "近似对称（正态分布）",
			}

			mockService.On("Judge", mock.AnythingOfType("*model.JudgeRequest")).Return(expectedResult, nil).Once()

			reqBody := model.JudgeRequest{
				Gender:       tc.gender,
				Age:          tc.age,
				Crowd:        tc.crowd,
				NutrientName: tc.nutrientName,
			}
			jsonBody, _ := json.Marshal(reqBody)

			w := httptest.NewRecorder()
			req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")

			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusOK, w.Code)

			var response model.JudgeResponse
			err := json.Unmarshal(w.Body.Bytes(), &response)
			assert.NoError(t, err)
			assert.Equal(t, 200, response.Code)

			mockService.AssertExpectations(t)
		})
	}
}

// TestJudgeDistribution_DifferentNutrients 测试不同营养素
func TestJudgeDistribution_DifferentNutrients(t *testing.T) {
	nutrients := []string{
		"蛋白质",
		"脂肪",
		"碳水化合物",
		"维生素A",
		"维生素C",
		"维生素D",
		"钙",
		"铁",
		"锌",
		"硒",
	}

	for _, nutrient := range nutrients {
		t.Run(nutrient, func(t *testing.T) {
			router := setupTestRouter()
			mockService := new(MockJudgeService)
			handler := NewJudgeHandler(mockService)

			router.POST("/api/distribution/judge", handler.JudgeDistribution)

			expectedResult := &model.DistributionResult{
				P5:               50.0,
				P50:              70.0,
				P95:              90.0,
				R1:               0.2857,
				R2:               0.2857,
				R3:               1.0,
				DistributionType: "近似对称（正态分布）",
			}

			mockService.On("Judge", mock.AnythingOfType("*model.JudgeRequest")).Return(expectedResult, nil).Once()

			reqBody := model.JudgeRequest{
				Gender:       "男",
				Age:          30,
				Crowd:        "成年人",
				NutrientName: nutrient,
			}
			jsonBody, _ := json.Marshal(reqBody)

			w := httptest.NewRecorder()
			req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")

			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusOK, w.Code)

			mockService.AssertExpectations(t)
		})
	}
}

// TestJudgeDistribution_WrongContentType 测试错误的内容类型
func TestJudgeDistribution_WrongContentType(t *testing.T) {
	router := setupTestRouter()
	mockService := new(MockJudgeService)
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

	reqBody := `gender=男&age=30&crowd=成年人&nutrient_name=蛋白质`

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	router.ServeHTTP(w, req)

	// Gin 会尝试绑定，但可能会失败
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// BenchmarkJudgeDistribution 基准测试 Handler
func BenchmarkJudgeDistribution(b *testing.B) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	mockService := new(MockJudgeService)
	handler := NewJudgeHandler(mockService)

	router.POST("/api/distribution/judge", handler.JudgeDistribution)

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

	reqBody := model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}
	jsonBody, _ := json.Marshal(reqBody)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)
	}
}
