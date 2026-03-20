package service

import (
	"distribution-judge-from-db/model"
	"distribution-judge-from-db/repository"
	"errors"
	"math"
)

type JudgeService interface {
	Judge(req *model.JudgeRequest) (*model.DistributionResult, error)
}

type judgeService struct {
	nutrientRepo repository.NutrientRepository
}

func NewJudgeService(nutrientRepo repository.NutrientRepository) JudgeService {
	return &judgeService{nutrientRepo: nutrientRepo}
}

func (s *judgeService) Judge(req *model.JudgeRequest) (*model.DistributionResult, error) {
	// 查询平均摄入量
	average, err := s.nutrientRepo.FindAverage(req.Gender, req.Age, req.NutrientName)
	if err != nil {
		return nil, errors.New("未找到该人群该营养素的平均摄入数据")
	}

	// 查询变异系数
	variation, err := s.nutrientRepo.FindVariation(req.Gender, req.Age, req.NutrientName)
	if err != nil {
		return nil, errors.New("缺少变异数据")
	}

	// 计算标准差：均值 * 变异系数
	// 注意：数据库中 cv_value 存储的是百分比值（如 80.0 表示 80%）, 需要除以 100 转换为小数
	stdDev := average.Average * (variation.VariationCoef / 100.0)

	// 基于正态假设计算 P5, P50, P95
	// P50 = 均值
	// P5 = 均值 - 1.645 * 标准差 (正态分布下5%分位数对应的Z值)
	// P95 = 均值 + 1.645 * 标准差 (正态分布下95%分位数对应的Z值)
	p50 := average.Average
	p5 := p50 - 1.645*stdDev
	p95 := p50 + 1.645*stdDev

	// 确保分位数不为负数
	if p5 < 0 {
		p5 = 0
	}

	// 计算 R1, R2, R3
	// R1 = (P50 - P5) / P50
	// R2 = (P95 - P50) / P50
	// R3 = R2 / R1
	var r1, r2, r3 float64
	if p50 > 0 {
		r1 = (p50 - p5) / p50
		r2 = (p95 - p50) / p50
		if r1 > 0 {
			r3 = r2 / r1
		}
	}

	// 判断分布形态
	distributionType := judgeDistributionType(r3)

	return &model.DistributionResult{
		P5:               round(p5, 2),
		P50:              round(p50, 2),
		P95:              round(p95, 2),
		R1:               round(r1, 4),
		R2:               round(r2, 4),
		R3:               round(r3, 4),
		DistributionType: distributionType,
	}, nil
}

func judgeDistributionType(r3 float64) string {
	switch {
	case r3 < 0.4:
		return "高度正偏态"
	case r3 >= 0.4 && r3 < 0.6:
		return "中度正偏态"
	case r3 >= 0.6 && r3 < 0.8:
		return "轻度正偏态"
	case r3 >= 0.8 && r3 < 1.2:
		return "近似对称（正态分布）"
	case r3 >= 1.2 && r3 < 1.4:
		return "轻度负偏态"
	case r3 >= 1.4 && r3 < 1.6:
		return "中度负偏态"
	case r3 >= 1.6:
		return "高度负偏态"
	default:
		return "无法判断"
	}
}

func round(x float64, n int) float64 {
	pow := math.Pow(10, float64(n))
	return math.Round(x*pow) / pow
}
