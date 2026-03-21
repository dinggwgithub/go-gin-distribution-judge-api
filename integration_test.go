package main

import (
	"bytes"
	"distribution-judge-from-db/config"
	"distribution-judge-from-db/handler"
	"distribution-judge-from-db/model"
	"distribution-judge-from-db/repository"
	"distribution-judge-from-db/service"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"
)

// IntegrationTestSuite 集成测试套件
type IntegrationTestSuite struct {
	suite.Suite
	db     *gorm.DB
	router *gin.Engine
}

// SetupSuite 设置测试套件
func (s *IntegrationTestSuite) SetupSuite() {
	// 设置测试模式
	gin.SetMode(gin.TestMode)

	// 尝试连接真实数据库，如果失败则跳过
	db, err := config.NewDB()
	if err != nil {
		s.T().Skipf("无法连接到数据库，跳过集成测试: %v", err)
		return
	}
	s.db = db

	// 初始化各层
	nutrientRepo := repository.NewNutrientRepository(s.db)
	judgeService := service.NewJudgeService(nutrientRepo)
	judgeHandler := handler.NewJudgeHandler(judgeService)

	// 设置路由
	s.router = gin.Default()
	api := s.router.Group("/api")
	{
		api.POST("/distribution/judge", judgeHandler.JudgeDistribution)
	}
}

// TearDownSuite 清理测试套件
func (s *IntegrationTestSuite) TearDownSuite() {
	if s.db != nil {
		sqlDB, err := s.db.DB()
		if err == nil {
			sqlDB.Close()
		}
	}
}

// TestIntegrationSuite 运行集成测试套件
func TestIntegrationSuite(t *testing.T) {
	// 检查是否设置了跳过集成测试的环境变量
	if os.Getenv("SKIP_INTEGRATION_TESTS") == "true" {
		t.Skip("跳过集成测试 (SKIP_INTEGRATION_TESTS=true)")
		return
	}
	suite.Run(t, new(IntegrationTestSuite))
}

// TestIntegration_NormalRequest 测试正常请求流程
func (s *IntegrationTestSuite) TestIntegration_NormalRequest() {
	if s.db == nil {
		s.T().Skip("数据库未连接，跳过此测试")
		return
	}

	// 准备请求数据
	reqBody := model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}
	jsonBody, _ := json.Marshal(reqBody)

	// 创建请求
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	// 执行请求
	s.router.ServeHTTP(w, req)

	// 验证响应
	s.Equal(http.StatusOK, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal(200, response.Code)
	s.Equal("success", response.Message)

	// 验证返回的数据结构
	resultData, _ := json.Marshal(response.Data)
	var result model.DistributionResult
	err = json.Unmarshal(resultData, &result)
	s.NoError(err)

	// 验证计算结果的有效性
	s.Greater(result.P5, 0)
	s.Greater(result.P50, 0)
	s.Greater(result.P95, 0)
	s.GreaterOrEqual(result.R1, 0)
	s.GreaterOrEqual(result.R2, 0)
	s.Greater(result.R3, 0)
	s.NotEmpty(result.DistributionType)

	// 验证分位数的逻辑关系: P5 < P50 < P95
	s.Less(result.P5, result.P50)
	s.Less(result.P50, result.P95)
}

// TestIntegration_DifferentGenders 测试不同性别的完整流程
func (s *IntegrationTestSuite) TestIntegration_DifferentGenders() {
	if s.db == nil {
		s.T().Skip("数据库未连接，跳过此测试")
		return
	}

	testCases := []struct {
		gender string
	}{
		{"男"},
		{"女"},
	}

	for _, tc := range testCases {
		s.Run(tc.gender, func() {
			reqBody := model.JudgeRequest{
				Gender:       tc.gender,
				Age:          30,
				Crowd:        "成年人",
				NutrientName: "蛋白质",
			}
			jsonBody, _ := json.Marshal(reqBody)

			w := httptest.NewRecorder()
			req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")

			s.router.ServeHTTP(w, req)

			s.Equal(http.StatusOK, w.Code)

			var response model.JudgeResponse
			err := json.Unmarshal(w.Body.Bytes(), &response)
			s.NoError(err)
			s.Equal(200, response.Code)
		})
	}
}

// TestIntegration_DifferentAges 测试不同年龄的完整流程
func (s *IntegrationTestSuite) TestIntegration_DifferentAges() {
	if s.db == nil {
		s.T().Skip("数据库未连接，跳过此测试")
		return
	}

	testCases := []struct {
		age   int
		crowd string
	}{
		{1, "婴幼儿"},
		{6, "儿童"},
		{15, "青少年"},
		{30, "成年人"},
		{65, "老年人"},
	}

	for _, tc := range testCases {
		s.Run(string(rune(tc.age)), func() {
			reqBody := model.JudgeRequest{
				Gender:       "男",
				Age:          tc.age,
				Crowd:        tc.crowd,
				NutrientName: "蛋白质",
			}
			jsonBody, _ := json.Marshal(reqBody)

			w := httptest.NewRecorder()
			req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")

			s.router.ServeHTTP(w, req)

			// 注意：如果数据库中没有对应的数据，可能会返回错误
			// 这里我们主要验证流程是否正常
			s.True(w.Code == http.StatusOK || w.Code == http.StatusInternalServerError)
		})
	}
}

// TestIntegration_DifferentNutrients 测试不同营养素的完整流程
func (s *IntegrationTestSuite) TestIntegration_DifferentNutrients() {
	if s.db == nil {
		s.T().Skip("数据库未连接，跳过此测试")
		return
	}

	nutrients := []string{
		"蛋白质",
		"脂肪",
		"碳水化合物",
		"维生素A",
		"维生素C",
		"钙",
		"铁",
	}

	for _, nutrient := range nutrients {
		s.Run(nutrient, func() {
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

			s.router.ServeHTTP(w, req)

			// 验证请求被正确处理（成功或返回业务错误）
			s.True(w.Code == http.StatusOK || w.Code == http.StatusInternalServerError)
		})
	}
}

// TestIntegration_InvalidRequest_MissingGender 测试无效请求 - 缺少性别
func (s *IntegrationTestSuite) TestIntegration_InvalidRequest_MissingGender() {
	if s.db == nil {
		s.T().Skip("数据库未连接，跳过此测试")
		return
	}

	reqBody := map[string]interface{}{
		"age":           30,
		"crowd":         "成年人",
		"nutrient_name": "蛋白质",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal(400, response.Code)
	s.Contains(response.Message, "请求参数错误")
}

// TestIntegration_InvalidRequest_InvalidAge 测试无效请求 - 无效年龄
func (s *IntegrationTestSuite) TestIntegration_InvalidRequest_InvalidAge() {
	if s.db == nil {
		s.T().Skip("数据库未连接，跳过此测试")
		return
	}

	reqBody := model.JudgeRequest{
		Gender:       "男",
		Age:          150, // 超过最大值120
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal(400, response.Code)
}

// TestIntegration_InvalidRequest_EmptyBody 测试无效请求 - 空请求体
func (s *IntegrationTestSuite) TestIntegration_InvalidRequest_EmptyBody() {
	if s.db == nil {
		s.T().Skip("数据库未连接，跳过此测试")
		return
	}

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBufferString(""))
	req.Header.Set("Content-Type", "application/json")

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)
}

// TestIntegration_InvalidRequest_InvalidJSON 测试无效请求 - 无效JSON
func (s *IntegrationTestSuite) TestIntegration_InvalidRequest_InvalidJSON() {
	if s.db == nil {
		s.T().Skip("数据库未连接，跳过此测试")
		return
	}

	invalidJSON := `{"gender": "男", "age": "invalid", "crowd": "成年人", "nutrient_name": "蛋白质"}`

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBufferString(invalidJSON))
	req.Header.Set("Content-Type", "application/json")

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)
}

// TestIntegration_NonExistentNutrient 测试不存在的营养素
func (s *IntegrationTestSuite) TestIntegration_NonExistentNutrient() {
	if s.db == nil {
		s.T().Skip("数据库未连接，跳过此测试")
		return
	}

	reqBody := model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "不存在的营养素XYZ123",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	s.router.ServeHTTP(w, req)

	// 应该返回服务器错误，因为数据不存在
	s.Equal(http.StatusInternalServerError, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal(500, response.Code)
	s.Contains(response.Message, "未找到")
}

// TestIntegration_NonExistentCrowd 测试不存在的人群
func (s *IntegrationTestSuite) TestIntegration_NonExistentCrowd() {
	if s.db == nil {
		s.T().Skip("数据库未连接，跳过此测试")
		return
	}

	reqBody := model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "不存在的人群",
		NutrientName: "蛋白质",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	s.router.ServeHTTP(w, req)

	// 应该返回服务器错误，因为数据不存在
	s.Equal(http.StatusInternalServerError, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal(500, response.Code)
}

// TestIntegration_ResponseTime 测试响应时间
func (s *IntegrationTestSuite) TestIntegration_ResponseTime() {
	if s.db == nil {
		s.T().Skip("数据库未连接，跳过此测试")
		return
	}

	reqBody := model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}
	jsonBody, _ := json.Marshal(reqBody)

	// 测试多次请求的平均响应时间
	var totalDuration time.Duration
	iterations := 10

	for i := 0; i < iterations; i++ {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")

		start := time.Now()
		s.router.ServeHTTP(w, req)
		duration := time.Since(start)

		totalDuration += duration
		s.Equal(http.StatusOK, w.Code)
	}

	avgDuration := totalDuration / time.Duration(iterations)
	s.T().Logf("平均响应时间: %v", avgDuration)

	// 断言平均响应时间小于1秒
	s.Less(avgDuration, time.Second)
}

// TestIntegration_ConcurrentRequests 测试并发请求
func (s *IntegrationTestSuite) TestIntegration_ConcurrentRequests() {
	if s.db == nil {
		s.T().Skip("数据库未连接，跳过此测试")
		return
	}

	reqBody := model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}
	jsonBody, _ := json.Marshal(reqBody)

	// 并发请求数
	concurrency := 10
	done := make(chan bool, concurrency)

	for i := 0; i < concurrency; i++ {
		go func() {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")

			s.router.ServeHTTP(w, req)

			// 验证响应
			if w.Code == http.StatusOK {
				var response model.JudgeResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				if err == nil && response.Code == 200 {
					done <- true
					return
				}
			}
			done <- false
		}()
	}

	// 等待所有请求完成并统计成功率
	successCount := 0
	for i := 0; i < concurrency; i++ {
		if <-done {
			successCount++
		}
	}

	s.T().Logf("并发请求成功率: %d/%d", successCount, concurrency)
	// 所有请求都应该成功
	s.Equal(concurrency, successCount)
}

// TestIntegration_DistributionTypes 测试各种分布形态
func (s *IntegrationTestSuite) TestIntegration_DistributionTypes() {
	if s.db == nil {
		s.T().Skip("数据库未连接，跳过此测试")
		return
	}

	// 测试不同的营养素，它们可能有不同的分布形态
	nutrients := []string{
		"蛋白质",
		"脂肪",
		"碳水化合物",
		"维生素A",
		"维生素C",
		"钙",
		"铁",
	}

	distributionTypes := make(map[string]bool)

	for _, nutrient := range nutrients {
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

		s.router.ServeHTTP(w, req)

		if w.Code == http.StatusOK {
			var response model.JudgeResponse
			err := json.Unmarshal(w.Body.Bytes(), &response)
			if err == nil && response.Code == 200 {
				resultData, _ := json.Marshal(response.Data)
				var result model.DistributionResult
				json.Unmarshal(resultData, &result)
				distributionTypes[result.DistributionType] = true
			}
		}
	}

	s.T().Logf("检测到的分布形态: %v", getKeys(distributionTypes))
	// 验证至少有一种分布形态被检测到
	s.Greater(len(distributionTypes), 0)
}

// TestIntegration_FullWorkflow 测试完整的工作流程
func (s *IntegrationTestSuite) TestIntegration_FullWorkflow() {
	if s.db == nil {
		s.T().Skip("数据库未连接，跳过此测试")
		return
	}

	// 步骤1: 发送有效请求
	reqBody := model.JudgeRequest{
		Gender:       "女",
		Age:          28,
		Crowd:        "成年人",
		NutrientName: "铁",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/distribution/judge", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	s.router.ServeHTTP(w, req)

	// 步骤2: 验证响应
	s.Equal(http.StatusOK, w.Code)

	var response model.JudgeResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal(200, response.Code)
	s.Equal("success", response.Message)

	// 步骤3: 验证数据结构
	resultData, _ := json.Marshal(response.Data)
	var result model.DistributionResult
	err = json.Unmarshal(resultData, &result)
	s.NoError(err)

	// 步骤4: 验证计算结果的有效性
	s.Greater(result.P5, 0)
	s.Greater(result.P50, 0)
	s.Greater(result.P95, 0)
	s.GreaterOrEqual(result.R1, 0)
	s.GreaterOrEqual(result.R2, 0)
	s.Greater(result.R3, 0)
	s.NotEmpty(result.DistributionType)

	// 步骤5: 验证分位数的逻辑关系
	s.Less(result.P5, result.P50)
	s.Less(result.P50, result.P95)

	// 步骤6: 验证 R1, R2, R3 的计算关系
	expectedR1 := (result.P50 - result.P5) / result.P50
	expectedR2 := (result.P95 - result.P50) / result.P50
	expectedR3 := expectedR2 / expectedR1

	s.InDelta(expectedR1, result.R1, 0.01)
	s.InDelta(expectedR2, result.R2, 0.01)
	s.InDelta(expectedR3, result.R3, 0.01)
}

// getKeys 获取map的所有key
func getKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// TestIntegration_WithRealDatabase 使用真实数据库的集成测试
func TestIntegration_WithRealDatabase(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION_TESTS") == "true" {
		t.Skip("跳过集成测试 (SKIP_INTEGRATION_TESTS=true)")
		return
	}

	// 尝试连接数据库
	db, err := config.NewDB()
	if err != nil {
		t.Skipf("无法连接到数据库，跳过集成测试: %v", err)
		return
	}
	defer func() {
		sqlDB, _ := db.DB()
		sqlDB.Close()
	}()

	// 初始化各层
	nutrientRepo := repository.NewNutrientRepository(db)
	judgeService := service.NewJudgeService(nutrientRepo)
	judgeHandler := handler.NewJudgeHandler(judgeService)

	// 设置路由
	gin.SetMode(gin.TestMode)
	router := gin.Default()
	api := router.Group("/api")
	{
		api.POST("/distribution/judge", judgeHandler.JudgeDistribution)
	}

	// 测试请求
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
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 200, response.Code)
	assert.Equal(t, "success", response.Message)

	t.Logf("集成测试成功，响应: %+v", response)
}

// BenchmarkIntegration_FullRequest 基准测试完整请求
func BenchmarkIntegration_FullRequest(b *testing.B) {
	// 尝试连接数据库
	db, err := config.NewDB()
	if err != nil {
		b.Skipf("无法连接到数据库，跳过基准测试: %v", err)
		return
	}
	defer func() {
		sqlDB, _ := db.DB()
		sqlDB.Close()
	}()

	// 初始化各层
	nutrientRepo := repository.NewNutrientRepository(db)
	judgeService := service.NewJudgeService(nutrientRepo)
	judgeHandler := handler.NewJudgeHandler(judgeService)

	// 设置路由
	gin.SetMode(gin.TestMode)
	router := gin.Default()
	api := router.Group("/api")
	{
		api.POST("/distribution/judge", judgeHandler.JudgeDistribution)
	}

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
