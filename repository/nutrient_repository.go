package repository

import (
	"distribution-judge-from-db/model"
	"gorm.io/gorm"
)

type NutrientRepository interface {
	FindAverage(gender string, age int, crowd string, nutrientName string) (*model.NutrientAverage, error)
	FindVariation(gender string, age int, crowd string, nutrientName string) (*model.NutrientVariation, error)
}

type nutrientRepository struct {
	db *gorm.DB
}

func NewNutrientRepository(db *gorm.DB) NutrientRepository {
	return &nutrientRepository{db: db}
}

func (r *nutrientRepository) FindAverage(gender string, age int, crowd string, nutrientName string) (*model.NutrientAverage, error) {
	var average model.NutrientAverage
	err := r.db.Where("gender = ? AND age = ? AND crowd = ? AND nutrient_name = ?",
		gender, age, crowd, nutrientName).First(&average).Error
	if err != nil {
		return nil, err
	}
	return &average, nil
}

func (r *nutrientRepository) FindVariation(gender string, age int, crowd string, nutrientName string) (*model.NutrientVariation, error) {
	var variation model.NutrientVariation
	err := r.db.Where("gender = ? AND age = ? AND crowd = ? AND nutrient_name = ?",
		gender, age, crowd, nutrientName).First(&variation).Error
	if err != nil {
		return nil, err
	}
	return &variation, nil
}
