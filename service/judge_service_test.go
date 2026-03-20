package service

import (
	"distribution-judge-from-db/model"
	"testing"

	"github.com/stretchr/testify/assert"
)

// MockRepository 用于测试的模拟仓库
type MockRepository struct{}

func (m *MockRepository) FindAverage(gender string, age int, crowd string, nutrientName string) (*model.NutrientAverage, error) {
	return &model.NutrientAverage{
		Gender:       gender,
		Age:          age,
		Crowd:        crowd,
		NutrientName: nutrientName,
		Average:      70.0,
	}, nil
}

func (m *MockRepository) FindVariation(gender string, age int, crowd string, nutrientName string) (*model.NutrientVariation, error) {
	return &model.NutrientVariation{
		Gender:        gender,
		Age:           age,
		Crowd:         crowd,
		NutrientName:  nutrientName,
		VariationCoef: 0.15, // 15% 变异系数
	}, nil
}

func TestJudgeDistribution(t *testing.T) {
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
}

func TestJudgeDistributionType(t *testing.T) {
	tests := []struct {
		r3       float64
		expected string
	}{
		{0.3, "高度正偏态"},
		{0.5, "中度正偏态"},
		{0.7, "轻度正偏态"},
		{1.0, "近似对称（正态分布）"},
		{1.3, "轻度负偏态"},
		{1.5, "中度负偏态"},
		{1.7, "高度负偏态"},
	}

	for _, test := range tests {
		result := judgeDistributionType(test.r3)
		assert.Equal(t, test.expected, result)
	}
}
