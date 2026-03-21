package service

import (
	"distribution-judge-from-db/model"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockNutrientRepository 用于测试的模拟仓库
type MockNutrientRepository struct {
	mock.Mock
}

func (m *MockNutrientRepository) FindAverage(gender string, age int, crowd string, nutrientName string) (*model.NutrientAverage, error) {
	args := m.Called(gender, age, crowd, nutrientName)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.NutrientAverage), args.Error(1)
}

func (m *MockNutrientRepository) FindVariation(gender string, age int, crowd string, nutrientName string) (*model.NutrientVariation, error) {
	args := m.Called(gender, age, crowd, nutrientName)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.NutrientVariation), args.Error(1)
}

func TestJudgeDistribution_NormalCase(t *testing.T) {
	mockRepo := new(MockNutrientRepository)
	service := NewJudgeService(mockRepo)

	req := &model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}

	mockRepo.On("FindAverage", "男", 30, "成年人", "蛋白质").Return(&model.NutrientAverage{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
		Average:      70.0,
	}, nil)

	mockRepo.On("FindVariation", "男", 30, "成年人", "蛋白质").Return(&model.NutrientVariation{
		Gender:        "男",
		Age:           30,
		Crowd:         "成年人",
		NutrientName:  "蛋白质",
		VariationCoef: 0.15,
	}, nil)

	result, err := service.Judge(req)

	assert.NoError(t, err)
	assert.NotNil(t, result)

	// 验证计算结果
	// 均值 = 70, 标准差 = 70 * 0.15 = 10.5
	// P5 = 70 - 1.645 * 10.5 ≈ 52.73
	// P50 = 70
	// P95 = 70 + 1.645 * 10.5 ≈ 87.27
	assert.InDelta(t, 52.73, result.P5, 0.1)
	assert.Equal(t, 70.0, result.P50)
	assert.InDelta(t, 87.27, result.P95, 0.1)

	// R1 = (70 - 52.73) / 70 ≈ 0.2467
	// R2 = (87.27 - 70) / 70 ≈ 0.2467
	// R3 = 0.2467 / 0.2467 = 1.0 → 近似对称（正态分布）
	assert.InDelta(t, 0.2467, result.R1, 0.001)
	assert.InDelta(t, 0.2467, result.R2, 0.001)
	assert.InDelta(t, 1.0, result.R3, 0.001)
	assert.Equal(t, "近似对称（正态分布）", result.DistributionType)

	mockRepo.AssertExpectations(t)
}

// TestJudgeDistribution_CVZero 测试变异系数为0的边界情况
func TestJudgeDistribution_CVZero(t *testing.T) {
	mockRepo := new(MockNutrientRepository)
	service := NewJudgeService(mockRepo)

	req := &model.JudgeRequest{
		Gender:       "女",
		Age:          25,
		Crowd:        "成年人",
		NutrientName: "维生素C",
	}

	mockRepo.On("FindAverage", "女", 25, "成年人", "维生素C").Return(&model.NutrientAverage{
		Gender:       "女",
		Age:          25,
		Crowd:        "成年人",
		NutrientName: "维生素C",
		Average:      100.0,
	}, nil)

	mockRepo.On("FindVariation", "女", 25, "成年人", "维生素C").Return(&model.NutrientVariation{
		Gender:        "女",
		Age:           25,
		Crowd:         "成年人",
		NutrientName:  "维生素C",
		VariationCoef: 0.0,
	}, nil)

	result, err := service.Judge(req)

	assert.NoError(t, err)
	assert.NotNil(t, result)

	// 当变异系数为0时，标准差为0，所有分位数都等于均值
	assert.Equal(t, 100.0, result.P5)
	assert.Equal(t, 100.0, result.P50)
	assert.Equal(t, 100.0, result.P95)
	assert.Equal(t, 0.0, result.R1)
	assert.Equal(t, 0.0, result.R2)
	// R3 = 0/0，应该保持为0
	assert.Equal(t, 0.0, result.R3)
	// 当R3为0时，应该是"高度正偏态"
	assert.Equal(t, "高度正偏态", result.DistributionType)

	mockRepo.AssertExpectations(t)
}

// TestJudgeDistribution_CVVeryLarge 测试变异系数极大的情况
func TestJudgeDistribution_CVVeryLarge(t *testing.T) {
	mockRepo := new(MockNutrientRepository)
	service := NewJudgeService(mockRepo)

	req := &model.JudgeRequest{
		Gender:       "男",
		Age:          40,
		Crowd:        "成年人",
		NutrientName: "脂肪",
	}

	mockRepo.On("FindAverage", "男", 40, "成年人", "脂肪").Return(&model.NutrientAverage{
		Gender:       "男",
		Age:          40,
		Crowd:        "成年人",
		NutrientName: "脂肪",
		Average:      50.0,
	}, nil)

	// 极大的变异系数 5.0 (500%)
	mockRepo.On("FindVariation", "男", 40, "成年人", "脂肪").Return(&model.NutrientVariation{
		Gender:        "男",
		Age:           40,
		Crowd:         "成年人",
		NutrientName:  "脂肪",
		VariationCoef: 5.0,
	}, nil)

	result, err := service.Judge(req)

	assert.NoError(t, err)
	assert.NotNil(t, result)

	// 标准差 = 50 * 5 = 250
	// P5 = 50 - 1.645 * 250 = 50 - 411.25 = -361.25，会被截断为0
	// P50 = 50
	// P95 = 50 + 1.645 * 250 = 461.25
	assert.Equal(t, 0.0, result.P5)
	assert.Equal(t, 50.0, result.P50)
	assert.InDelta(t, 461.25, result.P95, 0.1)

	// R1 = (50 - 0) / 50 = 1.0
	// R2 = (461.25 - 50) / 50 = 8.225
	// R3 = 8.225 / 1.0 = 8.225 → 高度负偏态
	assert.InDelta(t, 1.0, result.R1, 0.001)
	assert.InDelta(t, 8.225, result.R2, 0.001)
	assert.InDelta(t, 8.225, result.R3, 0.001)
	assert.Equal(t, "高度负偏态", result.DistributionType)

	mockRepo.AssertExpectations(t)
}

// TestJudgeDistribution_AverageZero 测试均值为0的边界情况
func TestJudgeDistribution_AverageZero(t *testing.T) {
	mockRepo := new(MockNutrientRepository)
	service := NewJudgeService(mockRepo)

	req := &model.JudgeRequest{
		Gender:       "女",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "某种营养素",
	}

	mockRepo.On("FindAverage", "女", 30, "成年人", "某种营养素").Return(&model.NutrientAverage{
		Gender:       "女",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "某种营养素",
		Average:      0.0,
	}, nil)

	mockRepo.On("FindVariation", "女", 30, "成年人", "某种营养素").Return(&model.NutrientVariation{
		Gender:        "女",
		Age:           30,
		Crowd:         "成年人",
		NutrientName:  "某种营养素",
		VariationCoef: 0.1,
	}, nil)

	result, err := service.Judge(req)

	assert.NoError(t, err)
	assert.NotNil(t, result)

	// 当均值为0时，所有值都为0
	assert.Equal(t, 0.0, result.P5)
	assert.Equal(t, 0.0, result.P50)
	assert.Equal(t, 0.0, result.P95)
	assert.Equal(t, 0.0, result.R1)
	assert.Equal(t, 0.0, result.R2)
	assert.Equal(t, 0.0, result.R3)
	assert.Equal(t, "高度正偏态", result.DistributionType)

	mockRepo.AssertExpectations(t)
}

// TestJudgeDistribution_CVVerySmall 测试变异系数极小的情况
func TestJudgeDistribution_CVVerySmall(t *testing.T) {
	mockRepo := new(MockNutrientRepository)
	service := NewJudgeService(mockRepo)

	req := &model.JudgeRequest{
		Gender:       "男",
		Age:          35,
		Crowd:        "成年人",
		NutrientName: "钙",
	}

	mockRepo.On("FindAverage", "男", 35, "成年人", "钙").Return(&model.NutrientAverage{
		Gender:       "男",
		Age:          35,
		Crowd:        "成年人",
		NutrientName: "钙",
		Average:      800.0,
	}, nil)

	// 极小的变异系数 0.001 (0.1%)
	mockRepo.On("FindVariation", "男", 35, "成年人", "钙").Return(&model.NutrientVariation{
		Gender:        "男",
		Age:           35,
		Crowd:         "成年人",
		NutrientName:  "钙",
		VariationCoef: 0.001,
	}, nil)

	result, err := service.Judge(req)

	assert.NoError(t, err)
	assert.NotNil(t, result)

	// 标准差 = 800 * 0.001 = 0.8
	// P5 = 800 - 1.645 * 0.8 ≈ 798.68
	// P50 = 800
	// P95 = 800 + 1.645 * 0.8 ≈ 801.32
	assert.InDelta(t, 798.68, result.P5, 0.1)
	assert.Equal(t, 800.0, result.P50)
	assert.InDelta(t, 801.32, result.P95, 0.1)

	// R1 ≈ R2 ≈ 0.001645，R3 ≈ 1.0 → 近似对称
	assert.InDelta(t, 1.0, result.R3, 0.01)
	assert.Equal(t, "近似对称（正态分布）", result.DistributionType)

	mockRepo.AssertExpectations(t)
}

// TestJudgeDistribution_FindAverageError 测试查询平均摄入量失败
func TestJudgeDistribution_FindAverageError(t *testing.T) {
	mockRepo := new(MockNutrientRepository)
	service := NewJudgeService(mockRepo)

	req := &model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "不存在的营养素",
	}

	mockRepo.On("FindAverage", "男", 30, "成年人", "不存在的营养素").Return(nil, errors.New("record not found"))

	result, err := service.Judge(req)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, "未找到该人群该营养素的平均摄入数据", err.Error())

	mockRepo.AssertExpectations(t)
}

// TestJudgeDistribution_FindVariationError 测试查询变异系数失败
func TestJudgeDistribution_FindVariationError(t *testing.T) {
	mockRepo := new(MockNutrientRepository)
	service := NewJudgeService(mockRepo)

	req := &model.JudgeRequest{
		Gender:       "女",
		Age:          25,
		Crowd:        "成年人",
		NutrientName: "铁",
	}

	mockRepo.On("FindAverage", "女", 25, "成年人", "铁").Return(&model.NutrientAverage{
		Gender:       "女",
		Age:          25,
		Crowd:        "成年人",
		NutrientName: "铁",
		Average:      15.0,
	}, nil)

	mockRepo.On("FindVariation", "女", 25, "成年人", "铁").Return(nil, errors.New("record not found"))

	result, err := service.Judge(req)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, "缺少变异数据", err.Error())

	mockRepo.AssertExpectations(t)
}

// TestJudgeDistributionType 测试各种分布形态判断
func TestJudgeDistributionType(t *testing.T) {
	tests := []struct {
		name     string
		r3       float64
		expected string
	}{
		{"高度正偏态-边界", 0.0, "高度正偏态"},
		{"高度正偏态-小于0.4", 0.3, "高度正偏态"},
		{"高度正偏态-接近0.4", 0.399, "高度正偏态"},
		{"中度正偏态-边界", 0.4, "中度正偏态"},
		{"中度正偏态-中间", 0.5, "中度正偏态"},
		{"中度正偏态-接近0.6", 0.599, "中度正偏态"},
		{"轻度正偏态-边界", 0.6, "轻度正偏态"},
		{"轻度正偏态-中间", 0.7, "轻度正偏态"},
		{"轻度正偏态-接近0.8", 0.799, "轻度正偏态"},
		{"近似对称-边界下限", 0.8, "近似对称（正态分布）"},
		{"近似对称-中间", 1.0, "近似对称（正态分布）"},
		{"近似对称-边界上限", 1.199, "近似对称（正态分布）"},
		{"轻度负偏态-边界", 1.2, "轻度负偏态"},
		{"轻度负偏态-中间", 1.3, "轻度负偏态"},
		{"轻度负偏态-接近1.4", 1.399, "轻度负偏态"},
		{"中度负偏态-边界", 1.4, "中度负偏态"},
		{"中度负偏态-中间", 1.5, "中度负偏态"},
		{"中度负偏态-接近1.6", 1.599, "中度负偏态"},
		{"高度负偏态-边界", 1.6, "高度负偏态"},
		{"高度负偏态-较大值", 2.0, "高度负偏态"},
		{"高度负偏态-极大值", 10.0, "高度负偏态"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := judgeDistributionType(test.r3)
			assert.Equal(t, test.expected, result, "R3=%f", test.r3)
		})
	}
}

// TestJudgeDistribution_PositiveSkewed 测试正偏态分布场景
// 注意：由于算法基于正态假设，R1 和 R2 近似相等，R3 接近 1
// 要测试正偏态，需要直接测试 judgeDistributionType 函数或使用模拟的 R3 值
func TestJudgeDistribution_PositiveSkewed(t *testing.T) {
	// 直接测试分布形态判断函数
	distributionType := judgeDistributionType(0.3)
	assert.Equal(t, "高度正偏态", distributionType)

	distributionType = judgeDistributionType(0.5)
	assert.Equal(t, "中度正偏态", distributionType)

	distributionType = judgeDistributionType(0.7)
	assert.Equal(t, "轻度正偏态", distributionType)
}

// TestJudgeDistribution_NegativeSkewed 测试负偏态分布场景
// 注意：由于算法基于正态假设，R1 和 R2 近似相等，R3 接近 1
// 直接测试 judgeDistributionType 函数对不同 R3 值的判断
func TestJudgeDistribution_NegativeSkewed(t *testing.T) {
	// 测试负偏态判断
	distributionType := judgeDistributionType(1.3)
	assert.Equal(t, "轻度负偏态", distributionType)

	distributionType = judgeDistributionType(1.5)
	assert.Equal(t, "中度负偏态", distributionType)

	distributionType = judgeDistributionType(1.7)
	assert.Equal(t, "高度负偏态", distributionType)
}

// TestJudgeDistribution_NormalDistribution 测试正态分布场景
func TestJudgeDistribution_NormalDistribution(t *testing.T) {
	mockRepo := new(MockNutrientRepository)
	service := NewJudgeService(mockRepo)

	req := &model.JudgeRequest{
		Gender:       "男",
		Age:          35,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}

	mockRepo.On("FindAverage", "男", 35, "成年人", "蛋白质").Return(&model.NutrientAverage{
		Gender:       "男",
		Age:          35,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
		Average:      65.0,
	}, nil)

	// 使用适中的变异系数，使得分布接近正态
	mockRepo.On("FindVariation", "男", 35, "成年人", "蛋白质").Return(&model.NutrientVariation{
		Gender:        "男",
		Age:           35,
		Crowd:         "成年人",
		NutrientName:  "蛋白质",
		VariationCoef: 0.2,
	}, nil)

	result, err := service.Judge(req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	// 验证接近正态分布
	assert.GreaterOrEqual(t, result.R3, 0.8)
	assert.LessOrEqual(t, result.R3, 1.2)
	assert.Equal(t, "近似对称（正态分布）", result.DistributionType)

	mockRepo.AssertExpectations(t)
}

// TestRound 测试四舍五入函数
func TestRound(t *testing.T) {
	tests := []struct {
		value    float64
		digits   int
		expected float64
	}{
		{3.14159, 2, 3.14},
		{3.14159, 3, 3.142},
		{2.5, 0, 3.0},
		{2.4, 0, 2.0},
		{123.456, 1, 123.5},
		{0.999, 2, 1.0},
		{-1.234, 2, -1.23},
		{-1.235, 2, -1.24},
	}

	for _, test := range tests {
		result := round(test.value, test.digits)
		assert.Equal(t, test.expected, result, "round(%f, %d)", test.value, test.digits)
	}
}

// BenchmarkJudge 基准测试 Judge 方法
func BenchmarkJudge(b *testing.B) {
	mockRepo := new(MockNutrientRepository)
	service := NewJudgeService(mockRepo)

	req := &model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}

	mockRepo.On("FindAverage", "男", 30, "成年人", "蛋白质").Return(&model.NutrientAverage{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
		Average:      70.0,
	}, nil)

	mockRepo.On("FindVariation", "男", 30, "成年人", "蛋白质").Return(&model.NutrientVariation{
		Gender:        "男",
		Age:           30,
		Crowd:         "成年人",
		NutrientName:  "蛋白质",
		VariationCoef: 0.15,
	}, nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = service.Judge(req)
	}
}

// BenchmarkJudgeDistributionType 基准测试分布形态判断
func BenchmarkJudgeDistributionType(b *testing.B) {
	testCases := []float64{0.3, 0.5, 0.7, 1.0, 1.3, 1.5, 1.7}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = judgeDistributionType(testCases[i%len(testCases)])
	}
}

// BenchmarkRound 基准测试四舍五入函数
func BenchmarkRound(b *testing.B) {
	testValues := []float64{3.14159, 2.71828, 1.41421, 0.57721, 1.61803}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = round(testValues[i%len(testValues)], 2)
	}
}
