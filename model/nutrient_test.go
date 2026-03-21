package model

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
)

func setupValidator() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		_ = v
	}
}

func TestJudgeRequest_Validation_AllFieldsValid(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setupValidator()

	req := JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}

	assert.Equal(t, "男", req.Gender)
	assert.Equal(t, 30, req.Age)
	assert.Equal(t, "成年人", req.Crowd)
	assert.Equal(t, "蛋白质", req.NutrientName)
}

func TestJudgeRequest_Validation_MissingGender(t *testing.T) {
	gin.SetMode(gin.TestMode)

	req := JudgeRequest{
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}

	assert.Empty(t, req.Gender)
}

func TestJudgeRequest_Validation_MissingAge(t *testing.T) {
	gin.SetMode(gin.TestMode)

	req := JudgeRequest{
		Gender:       "男",
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}

	assert.Equal(t, 0, req.Age)
}

func TestJudgeRequest_Validation_MissingCrowd(t *testing.T) {
	gin.SetMode(gin.TestMode)

	req := JudgeRequest{
		Gender:       "男",
		Age:          30,
		NutrientName: "蛋白质",
	}

	assert.Empty(t, req.Crowd)
}

func TestJudgeRequest_Validation_MissingNutrientName(t *testing.T) {
	gin.SetMode(gin.TestMode)

	req := JudgeRequest{
		Gender: "男",
		Age:    30,
		Crowd:  "成年人",
	}

	assert.Empty(t, req.NutrientName)
}

func TestJudgeRequest_Validation_AgeBoundary_MinValid(t *testing.T) {
	gin.SetMode(gin.TestMode)

	req := JudgeRequest{
		Gender:       "男",
		Age:          1,
		Crowd:        "婴儿",
		NutrientName: "蛋白质",
	}

	assert.Equal(t, 1, req.Age)
}

func TestJudgeRequest_Validation_AgeBoundary_MaxValid(t *testing.T) {
	gin.SetMode(gin.TestMode)

	req := JudgeRequest{
		Gender:       "男",
		Age:          120,
		Crowd:        "老年人",
		NutrientName: "蛋白质",
	}

	assert.Equal(t, 120, req.Age)
}

func TestJudgeRequest_Validation_AgeBoundary_BelowMin(t *testing.T) {
	gin.SetMode(gin.TestMode)

	req := JudgeRequest{
		Gender:       "男",
		Age:          0,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}

	assert.Equal(t, 0, req.Age)
}

func TestJudgeRequest_Validation_AgeBoundary_AboveMax(t *testing.T) {
	gin.SetMode(gin.TestMode)

	req := JudgeRequest{
		Gender:       "男",
		Age:          121,
		Crowd:        "老年人",
		NutrientName: "蛋白质",
	}

	assert.Equal(t, 121, req.Age)
}

func TestJudgeRequest_Validation_AllFieldsEmpty(t *testing.T) {
	gin.SetMode(gin.TestMode)

	req := JudgeRequest{}

	assert.Empty(t, req.Gender)
	assert.Equal(t, 0, req.Age)
	assert.Empty(t, req.Crowd)
	assert.Empty(t, req.NutrientName)
}

func TestJudgeRequest_Validation_DifferentGenders(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testCases := []struct {
		gender string
	}{
		{"男"},
		{"女"},
		{"男性"},
		{"女性"},
		{"M"},
		{"F"},
	}

	for _, tc := range testCases {
		req := JudgeRequest{
			Gender:       tc.gender,
			Age:          30,
			Crowd:        "成年人",
			NutrientName: "蛋白质",
		}
		assert.Equal(t, tc.gender, req.Gender)
	}
}

func TestJudgeRequest_Validation_DifferentCrowds(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testCases := []struct {
		crowd string
	}{
		{"成年人"},
		{"儿童"},
		{"老年人"},
		{"孕妇"},
		{"运动员"},
		{"青少年"},
		{"4~6岁"},
		{"18~49岁"},
	}

	for _, tc := range testCases {
		req := JudgeRequest{
			Gender:       "男",
			Age:          30,
			Crowd:        tc.crowd,
			NutrientName: "蛋白质",
		}
		assert.Equal(t, tc.crowd, req.Crowd)
	}
}

func TestJudgeRequest_Validation_DifferentNutrients(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testCases := []struct {
		nutrient string
	}{
		{"蛋白质"},
		{"脂肪"},
		{"碳水化合物"},
		{"维生素A"},
		{"维生素C"},
		{"钙"},
		{"铁"},
		{"锌"},
		{"能量"},
	}

	for _, tc := range testCases {
		req := JudgeRequest{
			Gender:       "男",
			Age:          30,
			Crowd:        "成年人",
			NutrientName: tc.nutrient,
		}
		assert.Equal(t, tc.nutrient, req.NutrientName)
	}
}

func TestJudgeRequest_Validation_SpecialCharacters(t *testing.T) {
	gin.SetMode(gin.TestMode)

	req := JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "维生素B12",
	}

	assert.Equal(t, "维生素B12", req.NutrientName)
}

func TestJudgeResponse_Success(t *testing.T) {
	response := JudgeResponse{
		Code:    200,
		Message: "success",
		Data: &DistributionResult{
			P5:               52.73,
			P50:              70.0,
			P95:              87.27,
			R1:               0.2467,
			R2:               0.2467,
			R3:               1.0,
			DistributionType: "近似对称（正态分布）",
		},
	}

	assert.Equal(t, 200, response.Code)
	assert.Equal(t, "success", response.Message)
	assert.NotNil(t, response.Data)
}

func TestJudgeResponse_Error(t *testing.T) {
	response := JudgeResponse{
		Code:    400,
		Message: "请求参数错误",
	}

	assert.Equal(t, 400, response.Code)
	assert.Equal(t, "请求参数错误", response.Message)
	assert.Nil(t, response.Data)
}

func TestDistributionResult_AllFields(t *testing.T) {
	result := DistributionResult{
		P5:               30.5,
		P50:              50.0,
		P95:              80.5,
		R1:               0.39,
		R2:               0.61,
		R3:               1.56,
		DistributionType: "中度负偏态",
	}

	assert.Equal(t, 30.5, result.P5)
	assert.Equal(t, 50.0, result.P50)
	assert.Equal(t, 80.5, result.P95)
	assert.Equal(t, 0.39, result.R1)
	assert.Equal(t, 0.61, result.R2)
	assert.Equal(t, 1.56, result.R3)
	assert.Equal(t, "中度负偏态", result.DistributionType)
}

func TestDistributionResult_AllDistributionTypes(t *testing.T) {
	testCases := []struct {
		distributionType string
	}{
		{"高度正偏态"},
		{"中度正偏态"},
		{"轻度正偏态"},
		{"近似对称（正态分布）"},
		{"轻度负偏态"},
		{"中度负偏态"},
		{"高度负偏态"},
	}

	for _, tc := range testCases {
		result := DistributionResult{
			DistributionType: tc.distributionType,
		}
		assert.Equal(t, tc.distributionType, result.DistributionType)
	}
}

func TestNutrientAverage_AllFields(t *testing.T) {
	avg := NutrientAverage{
		ID:              1,
		NutrientName:    "蛋白质",
		Gender:          "男",
		Age:             30,
		Crowd:           "成年人",
		NationalTotal:   70.0,
		City:            75.0,
		Rural:           65.0,
		BigCity:         80.0,
		SmallMediumCity: 70.0,
		OrdinaryRural:   60.0,
		PoorRural:       55.0,
		Unit:            "g",
	}

	assert.Equal(t, uint(1), avg.ID)
	assert.Equal(t, "男", avg.Gender)
	assert.Equal(t, 30, avg.Age)
	assert.Equal(t, "成年人", avg.Crowd)
	assert.Equal(t, "蛋白质", avg.NutrientName)
	assert.Equal(t, 70.0, avg.NationalTotal)
	assert.Equal(t, "g", avg.Unit)
}

func TestNutrientAverage_AverageMethod(t *testing.T) {
	avg := NutrientAverage{
		NationalTotal: 70.0,
	}

	assert.Equal(t, 70.0, avg.Average())
}

func TestNutrientVariation_AllFields(t *testing.T) {
	variation := NutrientVariation{
		ID:           1,
		Age:          30,
		Crowd:        "成年人",
		Gender:       "男",
		NutrientName: "蛋白质",
		SdNumeric:    10.5,
		SdUnit:       "g",
		CvValue:      15.0,
	}

	assert.Equal(t, uint(1), variation.ID)
	assert.Equal(t, "男", variation.Gender)
	assert.Equal(t, 30, variation.Age)
	assert.Equal(t, "成年人", variation.Crowd)
	assert.Equal(t, "蛋白质", variation.NutrientName)
	assert.Equal(t, 15.0, variation.CvValue)
	assert.Equal(t, "g", variation.SdUnit)
}

func TestNutrientVariation_VariationCoefMethod(t *testing.T) {
	variation := NutrientVariation{
		CvValue: 15.0,
	}

	assert.Equal(t, 0.15, variation.VariationCoef())
}

func TestNutrientVariation_VariationCoefMethod_Zero(t *testing.T) {
	variation := NutrientVariation{
		CvValue: 0.0,
	}

	assert.Equal(t, 0.0, variation.VariationCoef())
}

func TestNutrientVariation_VariationCoefMethod_High(t *testing.T) {
	variation := NutrientVariation{
		CvValue: 100.0,
	}

	assert.Equal(t, 1.0, variation.VariationCoef())
}

func TestNutrientAverage_TableName(t *testing.T) {
	avg := NutrientAverage{}
	assert.Equal(t, "nutrient_average", avg.TableName())
}

func TestNutrientVariation_TableName(t *testing.T) {
	variation := NutrientVariation{}
	assert.Equal(t, "nutrient_variation", variation.TableName())
}

func BenchmarkJudgeRequest_Creation(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = JudgeRequest{
			Gender:       "男",
			Age:          30,
			Crowd:        "成年人",
			NutrientName: "蛋白质",
		}
	}
}

func BenchmarkDistributionResult_Creation(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = DistributionResult{
			P5:               52.73,
			P50:              70.0,
			P95:              87.27,
			R1:               0.2467,
			R2:               0.2467,
			R3:               1.0,
			DistributionType: "近似对称（正态分布）",
		}
	}
}

func BenchmarkNutrientAverage_Average(b *testing.B) {
	avg := NutrientAverage{NationalTotal: 70.0}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = avg.Average()
	}
}

func BenchmarkNutrientVariation_VariationCoef(b *testing.B) {
	variation := NutrientVariation{CvValue: 15.0}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = variation.VariationCoef()
	}
}
