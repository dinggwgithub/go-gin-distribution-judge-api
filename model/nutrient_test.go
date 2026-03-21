package model

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupGinContext() (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	return c, w
}

// TestJudgeRequest_ValidRequest 测试有效的请求参数
func TestJudgeRequest_ValidRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	jsonData := `{"gender":"男","age":30,"crowd":"成年人","nutrient_name":"蛋白质"}`
	c.Request, _ = http.NewRequest("POST", "/test", bytes.NewBufferString(jsonData))
	c.Request.Header.Set("Content-Type", "application/json")

	var req JudgeRequest
	err := c.ShouldBindJSON(&req)

	assert.NoError(t, err)
	assert.Equal(t, "男", req.Gender)
	assert.Equal(t, 30, req.Age)
	assert.Equal(t, "成年人", req.Crowd)
	assert.Equal(t, "蛋白质", req.NutrientName)
}

// TestJudgeRequest_MissingGender 测试缺少性别字段
func TestJudgeRequest_MissingGender(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	jsonData := `{"age":30,"crowd":"成年人","nutrient_name":"蛋白质"}`
	c.Request, _ = http.NewRequest("POST", "/test", bytes.NewBufferString(jsonData))
	c.Request.Header.Set("Content-Type", "application/json")

	var req JudgeRequest
	err := c.ShouldBindJSON(&req)

	assert.Error(t, err)
}

// TestJudgeRequest_MissingAge 测试缺少年龄字段
func TestJudgeRequest_MissingAge(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	jsonData := `{"gender":"男","crowd":"成年人","nutrient_name":"蛋白质"}`
	c.Request, _ = http.NewRequest("POST", "/test", bytes.NewBufferString(jsonData))
	c.Request.Header.Set("Content-Type", "application/json")

	var req JudgeRequest
	err := c.ShouldBindJSON(&req)

	assert.Error(t, err)
}

// TestJudgeRequest_MissingCrowd 测试缺少人群字段
func TestJudgeRequest_MissingCrowd(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	jsonData := `{"gender":"男","age":30,"nutrient_name":"蛋白质"}`
	c.Request, _ = http.NewRequest("POST", "/test", bytes.NewBufferString(jsonData))
	c.Request.Header.Set("Content-Type", "application/json")

	var req JudgeRequest
	err := c.ShouldBindJSON(&req)

	assert.Error(t, err)
}

// TestJudgeRequest_MissingNutrientName 测试缺少营养素名称字段
func TestJudgeRequest_MissingNutrientName(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	jsonData := `{"gender":"男","age":30,"crowd":"成年人"}`
	c.Request, _ = http.NewRequest("POST", "/test", bytes.NewBufferString(jsonData))
	c.Request.Header.Set("Content-Type", "application/json")

	var req JudgeRequest
	err := c.ShouldBindJSON(&req)

	assert.Error(t, err)
}

// TestJudgeRequest_AgeTooSmall 测试年龄过小（小于1）
func TestJudgeRequest_AgeTooSmall(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	jsonData := `{"gender":"男","age":0,"crowd":"成年人","nutrient_name":"蛋白质"}`
	c.Request, _ = http.NewRequest("POST", "/test", bytes.NewBufferString(jsonData))
	c.Request.Header.Set("Content-Type", "application/json")

	var req JudgeRequest
	err := c.ShouldBindJSON(&req)

	assert.Error(t, err)
}

// TestJudgeRequest_AgeTooLarge 测试年龄过大（大于120）
func TestJudgeRequest_AgeTooLarge(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	jsonData := `{"gender":"男","age":121,"crowd":"成年人","nutrient_name":"蛋白质"}`
	c.Request, _ = http.NewRequest("POST", "/test", bytes.NewBufferString(jsonData))
	c.Request.Header.Set("Content-Type", "application/json")

	var req JudgeRequest
	err := c.ShouldBindJSON(&req)

	assert.Error(t, err)
}

// TestJudgeRequest_AgeBoundary_Min 测试年龄边界值 - 最小值1
func TestJudgeRequest_AgeBoundary_Min(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	jsonData := `{"gender":"男","age":1,"crowd":"婴幼儿","nutrient_name":"蛋白质"}`
	c.Request, _ = http.NewRequest("POST", "/test", bytes.NewBufferString(jsonData))
	c.Request.Header.Set("Content-Type", "application/json")

	var req JudgeRequest
	err := c.ShouldBindJSON(&req)

	assert.NoError(t, err)
	assert.Equal(t, 1, req.Age)
}

// TestJudgeRequest_AgeBoundary_Max 测试年龄边界值 - 最大值120
func TestJudgeRequest_AgeBoundary_Max(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	jsonData := `{"gender":"女","age":120,"crowd":"老年人","nutrient_name":"钙"}`
	c.Request, _ = http.NewRequest("POST", "/test", bytes.NewBufferString(jsonData))
	c.Request.Header.Set("Content-Type", "application/json")

	var req JudgeRequest
	err := c.ShouldBindJSON(&req)

	assert.NoError(t, err)
	assert.Equal(t, 120, req.Age)
}

// TestJudgeRequest_AgeBoundary_Normal 测试年龄边界值 - 正常值30
func TestJudgeRequest_AgeBoundary_Normal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	jsonData := `{"gender":"男","age":30,"crowd":"成年人","nutrient_name":"蛋白质"}`
	c.Request, _ = http.NewRequest("POST", "/test", bytes.NewBufferString(jsonData))
	c.Request.Header.Set("Content-Type", "application/json")

	var req JudgeRequest
	err := c.ShouldBindJSON(&req)

	assert.NoError(t, err)
	assert.Equal(t, 30, req.Age)
}

// TestJudgeRequest_DifferentGenders 测试不同性别的有效性
func TestJudgeRequest_DifferentGenders(t *testing.T) {
	testCases := []struct {
		gender string
		valid  bool
	}{
		{"男", true},
		{"女", true},
		{"Male", true},
		{"Female", true},
		{"M", true},
		{"F", true},
	}

	for _, tc := range testCases {
		t.Run(tc.gender, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			jsonData := `{"gender":"` + tc.gender + `","age":30,"crowd":"成年人","nutrient_name":"蛋白质"}`
			c.Request, _ = http.NewRequest("POST", "/test", bytes.NewBufferString(jsonData))
			c.Request.Header.Set("Content-Type", "application/json")

			var req JudgeRequest
			err := c.ShouldBindJSON(&req)

			if tc.valid {
				assert.NoError(t, err, "Gender: %s should be valid", tc.gender)
			} else {
				assert.Error(t, err, "Gender: %s should be invalid", tc.gender)
			}
		})
	}
}

// TestJudgeRequest_DifferentCrowds 测试不同人群的有效性
func TestJudgeRequest_DifferentCrowds(t *testing.T) {
	testCases := []struct {
		crowd string
	}{
		{"婴幼儿"},
		{"儿童"},
		{"青少年"},
		{"成年人"},
		{"孕妇"},
		{"乳母"},
		{"老年人"},
		{"Adult"},
	}

	for _, tc := range testCases {
		t.Run(tc.crowd, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			jsonData := `{"gender":"男","age":30,"crowd":"` + tc.crowd + `","nutrient_name":"蛋白质"}`
			c.Request, _ = http.NewRequest("POST", "/test", bytes.NewBufferString(jsonData))
			c.Request.Header.Set("Content-Type", "application/json")

			var req JudgeRequest
			err := c.ShouldBindJSON(&req)

			assert.NoError(t, err, "Crowd: %s should be valid", tc.crowd)
		})
	}
}

// TestJudgeRequest_DifferentNutrients 测试不同营养素的有效性
func TestJudgeRequest_DifferentNutrients(t *testing.T) {
	testCases := []struct {
		nutrient string
	}{
		{"蛋白质"},
		{"脂肪"},
		{"碳水化合物"},
		{"维生素A"},
		{"维生素C"},
		{"维生素D"},
		{"钙"},
		{"铁"},
		{"锌"},
		{"硒"},
		{"Protein"},
	}

	for _, tc := range testCases {
		t.Run(tc.nutrient, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			jsonData := `{"gender":"男","age":30,"crowd":"成年人","nutrient_name":"` + tc.nutrient + `"}`
			c.Request, _ = http.NewRequest("POST", "/test", bytes.NewBufferString(jsonData))
			c.Request.Header.Set("Content-Type", "application/json")

			var req JudgeRequest
			err := c.ShouldBindJSON(&req)

			assert.NoError(t, err, "Nutrient: %s should be valid", tc.nutrient)
		})
	}
}

// TestJudgeRequest_JSONBinding 测试JSON绑定
func TestJudgeRequest_JSONBinding(t *testing.T) {
	testCases := []struct {
		name      string
		json      string
		expectErr bool
	}{
		{
			name:      "有效请求",
			json:      `{"gender":"男","age":30,"crowd":"成年人","nutrient_name":"蛋白质"}`,
			expectErr: false,
		},
		{
			name:      "缺少gender",
			json:      `{"age":30,"crowd":"成年人","nutrient_name":"蛋白质"}`,
			expectErr: true,
		},
		{
			name:      "缺少age",
			json:      `{"gender":"男","crowd":"成年人","nutrient_name":"蛋白质"}`,
			expectErr: true,
		},
		{
			name:      "缺少crowd",
			json:      `{"gender":"男","age":30,"nutrient_name":"蛋白质"}`,
			expectErr: true,
		},
		{
			name:      "缺少nutrient_name",
			json:      `{"gender":"男","age":30,"crowd":"成年人"}`,
			expectErr: true,
		},
		{
			name:      "age为0",
			json:      `{"gender":"男","age":0,"crowd":"成年人","nutrient_name":"蛋白质"}`,
			expectErr: true,
		},
		{
			name:      "age为负数",
			json:      `{"gender":"男","age":-1,"crowd":"成年人","nutrient_name":"蛋白质"}`,
			expectErr: true,
		},
		{
			name:      "age过大",
			json:      `{"gender":"男","age":121,"crowd":"成年人","nutrient_name":"蛋白质"}`,
			expectErr: true,
		},
		{
			name:      "age为1（边界）",
			json:      `{"gender":"男","age":1,"crowd":"婴幼儿","nutrient_name":"蛋白质"}`,
			expectErr: false,
		},
		{
			name:      "age为120（边界）",
			json:      `{"gender":"女","age":120,"crowd":"老年人","nutrient_name":"钙"}`,
			expectErr: false,
		},
		{
			name:      "无效JSON格式",
			json:      `{"gender":"男","age":30,"crowd":"成年人","nutrient_name":"蛋白质"`,
			expectErr: true,
		},
		{
			name:      "age类型错误",
			json:      `{"gender":"男","age":"thirty","crowd":"成年人","nutrient_name":"蛋白质"}`,
			expectErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			c.Request, _ = http.NewRequest("POST", "/test", bytes.NewBufferString(tc.json))
			c.Request.Header.Set("Content-Type", "application/json")

			var req JudgeRequest
			err := c.ShouldBindJSON(&req)

			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestNutrientAverage_Struct 测试 NutrientAverage 结构体
func TestNutrientAverage_Struct(t *testing.T) {
	avg := NutrientAverage{
		ID:           1,
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
		Average:      70.5,
	}

	assert.Equal(t, uint(1), avg.ID)
	assert.Equal(t, "男", avg.Gender)
	assert.Equal(t, 30, avg.Age)
	assert.Equal(t, "成年人", avg.Crowd)
	assert.Equal(t, "蛋白质", avg.NutrientName)
	assert.Equal(t, 70.5, avg.Average)
}

// TestNutrientVariation_Struct 测试 NutrientVariation 结构体
func TestNutrientVariation_Struct(t *testing.T) {
	variation := NutrientVariation{
		ID:            1,
		Gender:        "女",
		Age:           25,
		Crowd:         "成年人",
		NutrientName:  "维生素C",
		VariationCoef: 0.15,
	}

	assert.Equal(t, uint(1), variation.ID)
	assert.Equal(t, "女", variation.Gender)
	assert.Equal(t, 25, variation.Age)
	assert.Equal(t, "成年人", variation.Crowd)
	assert.Equal(t, "维生素C", variation.NutrientName)
	assert.Equal(t, 0.15, variation.VariationCoef)
}

// TestDistributionResult_Struct 测试 DistributionResult 结构体
func TestDistributionResult_Struct(t *testing.T) {
	result := DistributionResult{
		P5:               52.73,
		P50:              70.0,
		P95:              87.27,
		R1:               0.2467,
		R2:               0.2467,
		R3:               1.0,
		DistributionType: "近似对称（正态分布）",
	}

	assert.Equal(t, 52.73, result.P5)
	assert.Equal(t, 70.0, result.P50)
	assert.Equal(t, 87.27, result.P95)
	assert.Equal(t, 0.2467, result.R1)
	assert.Equal(t, 0.2467, result.R2)
	assert.Equal(t, 1.0, result.R3)
	assert.Equal(t, "近似对称（正态分布）", result.DistributionType)
}

// TestJudgeResponse_Struct 测试 JudgeResponse 结构体
func TestJudgeResponse_Struct(t *testing.T) {
	result := DistributionResult{
		P5:               52.73,
		P50:              70.0,
		P95:              87.27,
		R1:               0.2467,
		R2:               0.2467,
		R3:               1.0,
		DistributionType: "近似对称（正态分布）",
	}

	response := JudgeResponse{
		Code:    200,
		Message: "success",
		Data:    result,
	}

	assert.Equal(t, 200, response.Code)
	assert.Equal(t, "success", response.Message)

	data, ok := response.Data.(DistributionResult)
	assert.True(t, ok)
	assert.Equal(t, 52.73, data.P5)
}

// TestJudgeResponse_ErrorResponse 测试错误响应结构体
func TestJudgeResponse_ErrorResponse(t *testing.T) {
	response := JudgeResponse{
		Code:    400,
		Message: "请求参数错误",
		Data:    nil,
	}

	assert.Equal(t, 400, response.Code)
	assert.Equal(t, "请求参数错误", response.Message)
	assert.Nil(t, response.Data)
}

// TestJudgeRequest_JSONMarshalUnmarshal 测试 JSON 序列化和反序列化
func TestJudgeRequest_JSONMarshalUnmarshal(t *testing.T) {
	original := JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(original)
	assert.NoError(t, err)

	// Unmarshal from JSON
	var unmarshaled JudgeRequest
	err = json.Unmarshal(jsonData, &unmarshaled)
	assert.NoError(t, err)

	assert.Equal(t, original.Gender, unmarshaled.Gender)
	assert.Equal(t, original.Age, unmarshaled.Age)
	assert.Equal(t, original.Crowd, unmarshaled.Crowd)
	assert.Equal(t, original.NutrientName, unmarshaled.NutrientName)
}

// TestDistributionResult_JSONMarshalUnmarshal 测试 DistributionResult JSON 序列化和反序列化
func TestDistributionResult_JSONMarshalUnmarshal(t *testing.T) {
	original := DistributionResult{
		P5:               52.73,
		P50:              70.0,
		P95:              87.27,
		R1:               0.2467,
		R2:               0.2467,
		R3:               1.0,
		DistributionType: "近似对称（正态分布）",
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(original)
	assert.NoError(t, err)

	// Unmarshal from JSON
	var unmarshaled DistributionResult
	err = json.Unmarshal(jsonData, &unmarshaled)
	assert.NoError(t, err)

	assert.InDelta(t, original.P5, unmarshaled.P5, 0.01)
	assert.InDelta(t, original.P50, unmarshaled.P50, 0.01)
	assert.InDelta(t, original.P95, unmarshaled.P95, 0.01)
	assert.InDelta(t, original.R1, unmarshaled.R1, 0.0001)
	assert.InDelta(t, original.R2, unmarshaled.R2, 0.0001)
	assert.InDelta(t, original.R3, unmarshaled.R3, 0.0001)
	assert.Equal(t, original.DistributionType, unmarshaled.DistributionType)
}

// BenchmarkJudgeRequest_JSONMarshal 基准测试 JSON 序列化
func BenchmarkJudgeRequest_JSONMarshal(b *testing.B) {
	req := JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = json.Marshal(req)
	}
}

// BenchmarkJudgeRequest_JSONUnmarshal 基准测试 JSON 反序列化
func BenchmarkJudgeRequest_JSONUnmarshal(b *testing.B) {
	jsonData := []byte(`{"gender":"男","age":30,"crowd":"成年人","nutrient_name":"蛋白质"}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var req JudgeRequest
		_ = json.Unmarshal(jsonData, &req)
	}
}
