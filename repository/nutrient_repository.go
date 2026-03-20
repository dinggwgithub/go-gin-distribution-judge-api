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

// mapAgeToAverageAge 将具体年龄映射到 nutrient_average 表中的年龄段
func mapAgeToAverageAge(age int) int {
	switch {
	case age >= 70:
		return 70
	case age >= 60:
		return 60
	case age >= 45:
		return 45
	case age >= 30:
		return 30
	case age >= 18:
		return 18
	default:
		return 18
	}
}

// mapAgeToVariationAge 将具体年龄映射到 nutrient_variation 表中的年龄段
func mapAgeToVariationAge(age int) int {
	switch {
	case age >= 80:
		return 80
	case age >= 65:
		return 65
	case age >= 50:
		return 50
	case age >= 18:
		return 18
	default:
		return 18
	}
}

func (r *nutrientRepository) FindAverage(gender string, age int, nutrientName string) (*model.NutrientAverage, error) {
	mappedAge := mapAgeToAverageAge(age)
	var average model.NutrientAverage
	err := r.db.Where("gender = ? AND age = ? AND nutrient_name = ?",
		gender, mappedAge, nutrientName).First(&average).Error
	if err != nil {
		return nil, err
	}
	return &average, nil
}

func (r *nutrientRepository) FindVariation(gender string, age int, nutrientName string) (*model.NutrientVariation, error) {
	mappedAge := mapAgeToVariationAge(age)
	var variation model.NutrientVariation
	err := r.db.Where("gender = ? AND age = ? AND nutrient_name = ?",
		gender, mappedAge, nutrientName).First(&variation).Error
	if err != nil {
		return nil, err
	}
	return &variation, nil
}
