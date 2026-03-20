package service

import (
	"distribution-judge-from-db/model"
	"testing"

	"github.com/stretchr/testify/assert"
)

// MockRepository 用于测试的模拟仓库
type MockRepository struct{}

func (m *MockRepository) FindAverage(gender string, age int, nutrientName string) (*model.NutrientAverage, error) {
	return &model.NutrientAverage{
		Gender:       gender,
		Age:          age,
		NutrientName: nutrientName,
		Average:      74.3, // 维生素C的平均摄入量
	}, nil
}

func (m *MockRepository) FindVariation(gender string, age int, nutrientName string) (*model.NutrientVariation, error) {
	return &model.NutrientVariation{
		Gender:        gender,
		Age:           age,
		NutrientName:  nutrientName,
		VariationCoef: 80.0, // 80% 变异系数（数据库中存储的百分比值）
	}, nil
}

func TestJudgeDistribution(t *testing.T) {
	mockRepo := &MockRepository{}
	service := NewJudgeService(mockRepo)

	// 测试用例：19岁，男，维生素C
	req := &model.JudgeRequest{
		Gender:       "男",
		Age:          19,
		NutrientName: "维生素C",
	}

	result, err := service.Judge(req)

	assert.NoError(t, err)
	assert.NotNil(t, result)

	// 验证计算结果
	// 均值 = 74.3, 变异系数 = 80%, 标准差 = 74.3 * 0.8 = 59.44
	// P5 = 74.3 - 1.645 * 59.44 ≈ 0 (为负数，被截断为0)
	// P50 = 74.3
	// P95 = 74.3 + 1.645 * 59.44 ≈ 172.08
	assert.Equal(t, 0.0, result.P5)
	assert.Equal(t, 74.3, result.P50)
	assert.InDelta(t, 172.08, result.P95, 0.1)

	// R1 = (74.3 - 0) / 74.3 = 1.0
	// R2 = (172.08 - 74.3) / 74.3 ≈ 1.316
	// R3 = 1.316 / 1.0 = 1.316 → 轻度负偏态
	assert.InDelta(t, 1.0, result.R1, 0.001)
	assert.InDelta(t, 1.316, result.R2, 0.001)
	assert.InDelta(t, 1.316, result.R3, 0.001)
	assert.Equal(t, "轻度负偏态", result.DistributionType)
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
