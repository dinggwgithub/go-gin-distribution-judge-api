package service

import (
	"distribution-judge-from-db/model"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

type MockRepository struct {
	averageData        *model.NutrientAverage
	averageErr         error
	variationData      *model.NutrientVariation
	variationErr       error
	findAverageCalls   int
	findVariationCalls int
}

func (m *MockRepository) FindAverage(gender string, age int, crowd string, nutrientName string) (*model.NutrientAverage, error) {
	m.findAverageCalls++
	if m.averageErr != nil {
		return nil, m.averageErr
	}
	if m.averageData != nil {
		return m.averageData, nil
	}
	return &model.NutrientAverage{
		Gender:        gender,
		Age:           age,
		Crowd:         crowd,
		NutrientName:  nutrientName,
		NationalTotal: 70.0,
	}, nil
}

func (m *MockRepository) FindVariation(gender string, age int, crowd string, nutrientName string) (*model.NutrientVariation, error) {
	m.findVariationCalls++
	if m.variationErr != nil {
		return nil, m.variationErr
	}
	if m.variationData != nil {
		return m.variationData, nil
	}
	return &model.NutrientVariation{
		Gender:       gender,
		Age:          age,
		Crowd:        crowd,
		NutrientName: nutrientName,
		CvValue:      15.0,
	}, nil
}

func TestJudgeService_Judge_NormalCase(t *testing.T) {
	mockRepo := &MockRepository{}
	service := NewJudgeService(mockRepo)

	req := &model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}

	result, err := service.Judge(req)

	assert.NoError(t, err)
	assert.NotNil(t, result)

	assert.InDelta(t, 52.73, result.P5, 0.1)
	assert.Equal(t, 70.0, result.P50)
	assert.InDelta(t, 87.27, result.P95, 0.1)

	assert.InDelta(t, 0.2467, result.R1, 0.001)
	assert.InDelta(t, 0.2467, result.R2, 0.001)
	assert.InDelta(t, 1.0, result.R3, 0.001)
	assert.Equal(t, "近似对称（正态分布）", result.DistributionType)
}

func TestJudgeService_Judge_ZeroVariationCoef(t *testing.T) {
	mockRepo := &MockRepository{
		averageData: &model.NutrientAverage{
			Gender:        "男",
			Age:           30,
			Crowd:         "成年人",
			NutrientName:  "蛋白质",
			NationalTotal: 100.0,
		},
		variationData: &model.NutrientVariation{
			Gender:       "男",
			Age:          30,
			Crowd:        "成年人",
			NutrientName: "蛋白质",
			CvValue:      0.0,
		},
	}
	service := NewJudgeService(mockRepo)

	req := &model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}

	result, err := service.Judge(req)

	assert.NoError(t, err)
	assert.NotNil(t, result)

	assert.Equal(t, 100.0, result.P5)
	assert.Equal(t, 100.0, result.P50)
	assert.Equal(t, 100.0, result.P95)
	assert.Equal(t, 0.0, result.R1)
	assert.Equal(t, 0.0, result.R2)
	assert.Equal(t, 0.0, result.R3)
	assert.Equal(t, "高度正偏态", result.DistributionType)
}

func TestJudgeService_Judge_VerySmallAverage(t *testing.T) {
	mockRepo := &MockRepository{
		averageData: &model.NutrientAverage{
			Gender:        "男",
			Age:           30,
			Crowd:         "成年人",
			NutrientName:  "微量元素",
			NationalTotal: 0.001,
		},
		variationData: &model.NutrientVariation{
			Gender:       "男",
			Age:          30,
			Crowd:        "成年人",
			NutrientName: "微量元素",
			CvValue:      50.0,
		},
	}
	service := NewJudgeService(mockRepo)

	req := &model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "微量元素",
	}

	result, err := service.Judge(req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 0.0, result.P5)
	assert.InDelta(t, 0.001, result.P50, 0.001)
}

func TestJudgeService_Judge_VeryLargeAverage(t *testing.T) {
	mockRepo := &MockRepository{
		averageData: &model.NutrientAverage{
			Gender:        "男",
			Age:           30,
			Crowd:         "成年人",
			NutrientName:  "能量",
			NationalTotal: 1000000.0,
		},
		variationData: &model.NutrientVariation{
			Gender:       "男",
			Age:          30,
			Crowd:        "成年人",
			NutrientName: "能量",
			CvValue:      20.0,
		},
	}
	service := NewJudgeService(mockRepo)

	req := &model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "能量",
	}

	result, err := service.Judge(req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "近似对称（正态分布）", result.DistributionType)
}

func TestJudgeService_Judge_HighVariationCoef(t *testing.T) {
	mockRepo := &MockRepository{
		averageData: &model.NutrientAverage{
			Gender:        "男",
			Age:           30,
			Crowd:         "成年人",
			NutrientName:  "维生素A",
			NationalTotal: 100.0,
		},
		variationData: &model.NutrientVariation{
			Gender:       "男",
			Age:          30,
			Crowd:        "成年人",
			NutrientName: "维生素A",
			CvValue:      100.0,
		},
	}
	service := NewJudgeService(mockRepo)

	req := &model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "维生素A",
	}

	result, err := service.Judge(req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 0.0, result.P5)
	assert.Equal(t, 100.0, result.P50)
	assert.InDelta(t, 264.5, result.P95, 0.1)
}

func TestJudgeService_Judge_AverageNotFound(t *testing.T) {
	mockRepo := &MockRepository{
		averageErr: errors.New("record not found"),
	}
	service := NewJudgeService(mockRepo)

	req := &model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "不存在的营养素",
	}

	result, err := service.Judge(req)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, "未找到该人群该营养素的平均摄入数据", err.Error())
}

func TestJudgeService_Judge_VariationNotFound(t *testing.T) {
	mockRepo := &MockRepository{
		averageData: &model.NutrientAverage{
			Gender:        "男",
			Age:           30,
			Crowd:         "成年人",
			NutrientName:  "蛋白质",
			NationalTotal: 100.0,
		},
		variationErr: errors.New("record not found"),
	}
	service := NewJudgeService(mockRepo)

	req := &model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}

	result, err := service.Judge(req)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, "缺少变异数据", err.Error())
}

func TestJudgeDistributionType_AllTypes(t *testing.T) {
	tests := []struct {
		name     string
		r3       float64
		expected string
	}{
		{"高度正偏态-边界下限", 0.0, "高度正偏态"},
		{"高度正偏态-边界上限", 0.399, "高度正偏态"},
		{"中度正偏态-边界下限", 0.4, "中度正偏态"},
		{"中度正偏态-中间值", 0.5, "中度正偏态"},
		{"中度正偏态-边界上限", 0.599, "中度正偏态"},
		{"轻度正偏态-边界下限", 0.6, "轻度正偏态"},
		{"轻度正偏态-中间值", 0.7, "轻度正偏态"},
		{"轻度正偏态-边界上限", 0.799, "轻度正偏态"},
		{"近似对称-边界下限", 0.8, "近似对称（正态分布）"},
		{"近似对称-中间值", 1.0, "近似对称（正态分布）"},
		{"近似对称-边界上限", 1.199, "近似对称（正态分布）"},
		{"轻度负偏态-边界下限", 1.2, "轻度负偏态"},
		{"轻度负偏态-中间值", 1.3, "轻度负偏态"},
		{"轻度负偏态-边界上限", 1.399, "轻度负偏态"},
		{"中度负偏态-边界下限", 1.4, "中度负偏态"},
		{"中度负偏态-中间值", 1.5, "中度负偏态"},
		{"中度负偏态-边界上限", 1.599, "中度负偏态"},
		{"高度负偏态-边界下限", 1.6, "高度负偏态"},
		{"高度负偏态-中间值", 2.0, "高度负偏态"},
		{"高度负偏态-极大值", 100.0, "高度负偏态"},
		{"负值R3", -0.5, "高度正偏态"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := judgeDistributionType(tt.r3)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestRound(t *testing.T) {
	tests := []struct {
		value    float64
		decimals int
		expected float64
	}{
		{1.23456, 2, 1.23},
		{1.235, 2, 1.24},
		{1.23456, 4, 1.2346},
		{100.0, 0, 100.0},
		{0.0001, 2, 0.0},
		{99.999, 2, 100.0},
		{-1.234, 2, -1.23},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			result := round(tt.value, tt.decimals)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestJudgeService_Judge_DistributionTypeVerification(t *testing.T) {
	tests := []struct {
		name         string
		average      float64
		cvValue      float64
		expectedType string
	}{
		{"近似对称分布", 100.0, 15.0, "近似对称（正态分布）"},
		{"中度负偏态分布_p5截断", 100.0, 95.0, "中度负偏态"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &MockRepository{
				averageData: &model.NutrientAverage{
					Gender:        "男",
					Age:           30,
					Crowd:         "成年人",
					NutrientName:  "测试营养素",
					NationalTotal: tt.average,
				},
				variationData: &model.NutrientVariation{
					Gender:       "男",
					Age:          30,
					Crowd:        "成年人",
					NutrientName: "测试营养素",
					CvValue:      tt.cvValue,
				},
			}
			service := NewJudgeService(mockRepo)

			req := &model.JudgeRequest{
				Gender:       "男",
				Age:          30,
				Crowd:        "成年人",
				NutrientName: "测试营养素",
			}

			result, err := service.Judge(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedType, result.DistributionType)
		})
	}
}

func BenchmarkJudgeService_Judge(b *testing.B) {
	mockRepo := &MockRepository{
		averageData: &model.NutrientAverage{
			Gender:        "男",
			Age:           30,
			Crowd:         "成年人",
			NutrientName:  "蛋白质",
			NationalTotal: 70.0,
		},
		variationData: &model.NutrientVariation{
			Gender:       "男",
			Age:          30,
			Crowd:        "成年人",
			NutrientName: "蛋白质",
			CvValue:      15.0,
		},
	}
	service := NewJudgeService(mockRepo)

	req := &model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = service.Judge(req)
	}
}

func BenchmarkJudgeDistributionType(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = judgeDistributionType(1.0)
	}
}

func BenchmarkRound(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = round(1.23456789, 4)
	}
}
