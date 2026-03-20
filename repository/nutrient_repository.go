package repository

import (
	"distribution-judge-from-db/model"

	"gorm.io/gorm"
)

type NutrientRepository interface {
	FindAverage(gender string, age int, nutrientName string) (*model.NutrientAverage, error)
	FindVariation(gender string, age int, nutrientName string) (*model.NutrientVariation, error)
}

type nutrientRepository struct {
	db *gorm.DB
}

func NewNutrientRepository(db *gorm.DB) NutrientRepository {
	return &nutrientRepository{db: db}
}

// getAgeGroup 将实际年龄映射到数据库中的年龄分组
// 数据库年龄分组: 2, 4, 7, 11, 14, 18, 30, 45, 60, 70
func getAgeGroup(age int) int {
	switch {
	case age < 4:
		return 2
	case age < 7:
		return 4
	case age < 11:
		return 7
	case age < 14:
		return 11
	case age < 18:
		return 14
	case age < 30:
		return 18 // 18-29岁都匹配18岁分组
	case age < 45:
		return 30
	case age < 60:
		return 45
	case age < 70:
		return 60
	default:
		return 70
	}
}

func (r *nutrientRepository) FindAverage(gender string, age int, nutrientName string) (*model.NutrientAverage, error) {
	ageGroup := getAgeGroup(age)
	var average model.NutrientAverage
	err := r.db.Where("gender = ? AND age = ? AND nutrient_name = ?",
		gender, ageGroup, nutrientName).First(&average).Error
	if err != nil {
		return nil, err
	}
	return &average, nil
}

func (r *nutrientRepository) FindVariation(gender string, age int, nutrientName string) (*model.NutrientVariation, error) {
	ageGroup := getAgeGroup(age)
	var variation model.NutrientVariation
	err := r.db.Where("gender = ? AND age = ? AND nutrient_name = ?",
		gender, ageGroup, nutrientName).First(&variation).Error
	if err != nil {
		return nil, err
	}
	return &variation, nil
}
