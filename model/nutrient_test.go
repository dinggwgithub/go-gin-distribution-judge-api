package model

import (
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
)

var validate = validator.New()

func TestJudgeRequest_Validation(t *testing.T) {
	tests := []struct {
		name     string
		request  JudgeRequest
		hasError bool
	}{
		{
			name: "有效请求",
			request: JudgeRequest{
				Gender:       "男",
				Age:          30,
				Crowd:        "成年人",
				NutrientName: "蛋白质",
			},
			hasError: false,
		},
		{
			name: "缺少Gender字段",
			request: JudgeRequest{
				Age:          30,
				Crowd:        "成年人",
				NutrientName: "蛋白质",
			},
			hasError: true,
		},
		{
			name: "缺少Age字段",
			request: JudgeRequest{
				Gender:       "男",
				Crowd:        "成年人",
				NutrientName: "蛋白质",
			},
			hasError: true,
		},
		{
			name: "缺少Crowd字段",
			request: JudgeRequest{
				Gender:       "男",
				Age:          30,
				NutrientName: "蛋白质",
			},
			hasError: true,
		},
		{
			name: "缺少NutrientName字段",
			request: JudgeRequest{
				Gender: "男",
				Age:    30,
				Crowd:  "成年人",
			},
			hasError: true,
		},
		{
			name: "Age小于最小值",
			request: JudgeRequest{
				Gender:       "男",
				Age:          0,
				Crowd:        "成年人",
				NutrientName: "蛋白质",
			},
			hasError: true,
		},
		{
			name: "Age等于最小值",
			request: JudgeRequest{
				Gender:       "男",
				Age:          1,
				Crowd:        "成年人",
				NutrientName: "蛋白质",
			},
			hasError: false,
		},
		{
			name: "Age大于最大值",
			request: JudgeRequest{
				Gender:       "男",
				Age:          121,
				Crowd:        "成年人",
				NutrientName: "蛋白质",
			},
			hasError: true,
		},
		{
			name: "Age等于最大值",
			request: JudgeRequest{
				Gender:       "男",
				Age:          120,
				Crowd:        "成年人",
				NutrientName: "蛋白质",
			},
			hasError: false,
		},
		{
			name: "Age边界值-50",
			request: JudgeRequest{
				Gender:       "男",
				Age:          50,
				Crowd:        "成年人",
				NutrientName: "蛋白质",
			},
			hasError: false,
		},
		{
			name: "Gender为空字符串",
			request: JudgeRequest{
				Gender:       "",
				Age:          30,
				Crowd:        "成年人",
				NutrientName: "蛋白质",
			},
			hasError: true,
		},
		{
			name: "Crowd为空字符串",
			request: JudgeRequest{
				Gender:       "男",
				Age:          30,
				Crowd:        "",
				NutrientName: "蛋白质",
			},
			hasError: true,
		},
		{
			name: "NutrientName为空字符串",
			request: JudgeRequest{
				Gender:       "男",
				Age:          30,
				Crowd:        "成年人",
				NutrientName: "",
			},
			hasError: true,
		},
		{
			name: "Age为负数",
			request: JudgeRequest{
				Gender:       "男",
				Age:          -10,
				Crowd:        "成年人",
				NutrientName: "蛋白质",
			},
			hasError: true,
		},
		{
			name:     "所有字段都为空",
			request:  JudgeRequest{},
			hasError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validate.Struct(tt.request)
			if tt.hasError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestJudgeRequest_FieldValidation(t *testing.T) {
	t.Run("验证Age字段的最小值和最大值", func(t *testing.T) {
		// 测试Age=0（无效）
		req1 := JudgeRequest{
			Gender:       "男",
			Age:          0,
			Crowd:        "成年人",
			NutrientName: "蛋白质",
		}
		err := validate.Struct(req1)
		assert.Error(t, err)

		// 测试Age=1（有效）
		req2 := JudgeRequest{
			Gender:       "男",
			Age:          1,
			Crowd:        "成年人",
			NutrientName: "蛋白质",
		}
		err = validate.Struct(req2)
		assert.NoError(t, err)

		// 测试Age=120（有效）
		req3 := JudgeRequest{
			Gender:       "男",
			Age:          120,
			Crowd:        "成年人",
			NutrientName: "蛋白质",
		}
		err = validate.Struct(req3)
		assert.NoError(t, err)

		// 测试Age=121（无效）
		req4 := JudgeRequest{
			Gender:       "男",
			Age:          121,
			Crowd:        "成年人",
			NutrientName: "蛋白质",
		}
		err = validate.Struct(req4)
		assert.Error(t, err)
	})

	t.Run("验证必填字段", func(t *testing.T) {
		// 缺少Gender
		req1 := JudgeRequest{
			Age:          30,
			Crowd:        "成年人",
			NutrientName: "蛋白质",
		}
		err := validate.Struct(req1)
		assert.Error(t, err)

		// 缺少Age
		req2 := JudgeRequest{
			Gender:       "男",
			Crowd:        "成年人",
			NutrientName: "蛋白质",
		}
		err = validate.Struct(req2)
		assert.Error(t, err)

		// 缺少Crowd
		req3 := JudgeRequest{
			Gender:       "男",
			Age:          30,
			NutrientName: "蛋白质",
		}
		err = validate.Struct(req3)
		assert.Error(t, err)

		// 缺少NutrientName
		req4 := JudgeRequest{
			Gender: "男",
			Age:    30,
			Crowd:  "成年人",
		}
		err = validate.Struct(req4)
		assert.Error(t, err)
	})
}

// NutrientAverage结构测试
func TestNutrientAverage_Structure(t *testing.T) {
	average := NutrientAverage{
		ID:           1,
		Gender:       "男",
		Age:          30,
		Crowd:        "成年人",
		NutrientName: "蛋白质",
		Average:      70.5,
	}

	assert.Equal(t, uint(1), average.ID)
	assert.Equal(t, "男", average.Gender)
	assert.Equal(t, 30, average.Age)
	assert.Equal(t, "成年人", average.Crowd)
	assert.Equal(t, "蛋白质", average.NutrientName)
	assert.Equal(t, 70.5, average.Average)
}

// NutrientVariation结构测试
func TestNutrientVariation_Structure(t *testing.T) {
	variation := NutrientVariation{
		ID:            1,
		Gender:        "男",
		Age:           30,
		Crowd:         "成年人",
		NutrientName:  "蛋白质",
		VariationCoef: 0.15,
	}

	assert.Equal(t, uint(1), variation.ID)
	assert.Equal(t, "男", variation.Gender)
	assert.Equal(t, 30, variation.Age)
	assert.Equal(t, "成年人", variation.Crowd)
	assert.Equal(t, "蛋白质", variation.NutrientName)
	assert.Equal(t, 0.15, variation.VariationCoef)
}

// DistributionResult结构测试
func TestDistributionResult_Structure(t *testing.T) {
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

// JudgeResponse结构测试
func TestJudgeResponse_Structure(t *testing.T) {
	response := JudgeResponse{
		Code:    200,
		Message: "success",
		Data:    nil,
	}

	assert.Equal(t, 200, response.Code)
	assert.Equal(t, "success", response.Message)
	assert.Nil(t, response.Data)

	// 测试带数据的响应
	data := DistributionResult{P50: 70.0}
	responseWithData := JudgeResponse{
		Code:    200,
		Message: "success",
		Data:    data,
	}

	assert.Equal(t, 200, responseWithData.Code)
	assert.Equal(t, "success", responseWithData.Message)
	assert.NotNil(t, responseWithData.Data)
}
