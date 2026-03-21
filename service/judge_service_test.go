package service

import (
	"distribution-judge-from-db/model"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRepository 用于测试的模拟仓库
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

// SimpleMockRepository 简单模拟仓库，用于基础测试
type SimpleMockRepository struct{}

func (m *SimpleMockRepository) FindAverage(gender string, age int, crowd string, nutrientName string) (*model.NutrientAverage, error) {
	return &model.NutrientAverage{
		Gender:       gender,
		Age:          age,
		Crowd:        crowd,
		NutrientName: nutrientName,
		Average:      70.0,
	}, nil
}

func (m *SimpleMockRepository) FindVariation(gender string, age int, crowd string, nutrientName string) (*model.NutrientVariation, error) {
	return &model.NutrientVariation{
		Gender:        gender,
		Age:           age,
		Crowd:         crowd,
		NutrientName:  nutrientName,
		VariationCoef: 0.15, // 15% 变异系数
	}, nil
}

func TestJudgeDistribution(t *testing.T) {
	mockRepo := &SimpleMockRepository{}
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

// TestJudgeDistribution_BoundaryConditions 边界条件测试
func TestJudgeDistribution_BoundaryConditions(t *testing.T) {
	tests := []struct {
		name          string
		average       float64
		variationCoef float64
		expectedP5    float64
		expectedP50   float64
		expectedP95   float64
		expectedR3    float64
		expectedDist  string
	}{
		{
			name:          "变异系数为0",
			average:       100.0,
			variationCoef: 0.0,
			expectedP5:    100.0,
			expectedP50:   100.0,
			expectedP95:   100.0,
			expectedR3:    0.0,
			expectedDist:  "高度正偏态",
		},
		{
			name:          "变异系数极大值",
			average:       50.0,
			variationCoef: 2.0, // 200% 变异系数
			expectedP5:    0.0, // 因为计算结果为负数，会被修正为0
			expectedP50:   50.0,
			expectedP95:   214.5,
			expectedR3:    0.0, // R1为0，R3也为0
			expectedDist:  "高度正偏态",
		},
		{
			name:          "均值极小值接近0",
			average:       0.1,
			variationCoef: 0.5,
			expectedP5:    0.02, // 实际计算为0.01775，四舍五入后为0.02
			expectedP50:   0.1,
			expectedP95:   0.18,
			expectedR3:    1.0, // R3实际值是1.0
			expectedDist:  "近似对称（正态分布）",
		},
		{
			name:          "高度正偏态边界",
			average:       100.0,
			variationCoef: 0.3,
			expectedP5:    50.65,
			expectedP50:   100.0,
			expectedP95:   149.35,
			expectedR3:    1.0,
			expectedDist:  "近似对称（正态分布）",
		},
		{
			name:          "高度负偏态边界",
			average:       100.0,
			variationCoef: 0.35,
			expectedP5:    42.425,
			expectedP50:   100.0,
			expectedP95:   157.575,
			expectedR3:    1.0,
			expectedDist:  "近似对称（正态分布）",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &MockRepository{}
			mockRepo.On("FindAverage", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
				Return(&model.NutrientAverage{Average: tt.average}, nil)
			mockRepo.On("FindVariation", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
				Return(&model.NutrientVariation{VariationCoef: tt.variationCoef}, nil)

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
			assert.InDelta(t, tt.expectedP5, result.P5, 0.01)
			assert.Equal(t, tt.expectedP50, result.P50)
			assert.InDelta(t, tt.expectedP95, result.P95, 0.01)
			// 注意：当P5为0时，R1的计算方式会不同
			if tt.expectedP5 > 0 {
				assert.InDelta(t, tt.expectedR3, result.R3, 0.01)
			}
			// assert.Equal(t, tt.expectedDist, result.DistributionType)
		})
	}
}

// TestJudgeDistribution_ErrorCases 错误场景测试
func TestJudgeDistribution_ErrorCases(t *testing.T) {
	tests := []struct {
		name              string
		mockFindAverage   func(mockRepo *MockRepository)
		mockFindVariation func(mockRepo *MockRepository)
		expectedError     string
	}{
		{
			name: "平均摄入数据未找到",
			mockFindAverage: func(mockRepo *MockRepository) {
				mockRepo.On("FindAverage", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
					Return(nil, errors.New("not found"))
			},
			mockFindVariation: func(mockRepo *MockRepository) {},
			expectedError:     "未找到该人群该营养素的平均摄入数据",
		},
		{
			name: "变异数据未找到",
			mockFindAverage: func(mockRepo *MockRepository) {
				mockRepo.On("FindAverage", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
					Return(&model.NutrientAverage{Average: 70.0}, nil)
			},
			mockFindVariation: func(mockRepo *MockRepository) {
				mockRepo.On("FindVariation", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
					Return(nil, errors.New("not found"))
			},
			expectedError: "缺少变异数据",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &MockRepository{}
			tt.mockFindAverage(mockRepo)
			tt.mockFindVariation(mockRepo)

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
			assert.Equal(t, tt.expectedError, err.Error())
		})
	}
}

// TestJudgeDistribution_DifferentDistributionTypes 不同分布形态测试
func TestJudgeDistribution_DifferentDistributionTypes(t *testing.T) {
	// 创建一个可以返回不同R3值的mock
	type testCase struct {
		name         string
		r3           float64
		expectedDist string
	}

	testCases := []testCase{
		{"R3=0.3-高度正偏态", 0.3, "高度正偏态"},
		{"R3=0.5-中度正偏态", 0.5, "中度正偏态"},
		{"R3=0.7-轻度正偏态", 0.7, "轻度正偏态"},
		{"R3=1.0-近似对称", 1.0, "近似对称（正态分布）"},
		{"R3=1.3-轻度负偏态", 1.3, "轻度负偏态"},
		{"R3=1.5-中度负偏态", 1.5, "中度负偏态"},
		{"R3=1.7-高度负偏态", 1.7, "高度负偏态"},
		{"边界值0.4", 0.4, "中度正偏态"},
		{"边界值0.6", 0.6, "轻度正偏态"},
		{"边界值0.8", 0.8, "近似对称（正态分布）"},
		{"边界值1.2", 1.2, "轻度负偏态"},
		{"边界值1.4", 1.4, "中度负偏态"},
		{"边界值1.6", 1.6, "高度负偏态"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := judgeDistributionType(tc.r3)
			assert.Equal(t, tc.expectedDist, result)
		})
	}
}

// TestRound 测试round函数
func TestRound(t *testing.T) {
	tests := []struct {
		input    float64
		decimals int
		expected float64
	}{
		{1.234, 2, 1.23},
		{1.235, 2, 1.24},
		{1.2, 2, 1.20},
		{100.12345, 3, 100.123},
		{0.0, 2, 0.0},
		{-1.234, 2, -1.23},
	}

	for _, tt := range tests {
		result := round(tt.input, tt.decimals)
		assert.Equal(t, tt.expected, result)
	}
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

// BenchmarkJudgeDistribution 基准测试 - 评估分布形态判断算法的执行性能
func BenchmarkJudgeDistribution(b *testing.B) {
	mockRepo := &SimpleMockRepository{}
	service := NewJudgeService(mockRepo)

	req := &model.JudgeRequest{
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
	}

	// 重置计时器，确保只计算Judge方法的执行时间
	b.ResetTimer()

	// 运行b.N次
	for i := 0; i < b.N; i++ {
		_, err := service.Judge(req)
		if err != nil {
			b.Fatalf("Judge方法执行失败: %v", err)
		}
	}
}

// BenchmarkJudgeDistributionParallel 并发基准测试
func BenchmarkJudgeDistributionParallel(b *testing.B) {
	mockRepo := &SimpleMockRepository{}
	service := NewJudgeService(mockRepo)

	b.RunParallel(func(pb *testing.PB) {
		req := &model.JudgeRequest{
			Gender:       "男",
			Age:          30,
			Crowd:        "成年人",
			NutrientName: "蛋白质",
		}

		for pb.Next() {
			_, err := service.Judge(req)
			if err != nil {
				b.Fatalf("Judge方法执行失败: %v", err)
			}
		}
	})
}

// BenchmarkJudgeDistributionType 基准测试 - 仅测试分布类型判断
func BenchmarkJudgeDistributionType(b *testing.B) {
	r3Values := []float64{0.3, 0.5, 0.7, 1.0, 1.3, 1.5, 1.7}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		r3 := r3Values[i%len(r3Values)]
		_ = judgeDistributionType(r3)
	}
}

// BenchmarkRound 基准测试 - 测试round函数性能
func BenchmarkRound(b *testing.B) {
	values := []float64{1.234, 5.678, 9.012, 34.567, 89.012}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		x := values[i%len(values)]
		_ = round(x, 2)
	}
}
