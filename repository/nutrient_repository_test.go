package repository

import (
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func setupMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}

	gormDB, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open gorm connection: %v", err)
	}

	return gormDB, mock
}

func TestNutrientRepository_FindAverage_Success(t *testing.T) {
	db, mock := setupMockDB(t)
	repo := NewNutrientRepository(db)

	rows := sqlmock.NewRows([]string{"id", "nutrient_name", "gender", "age", "crowd", "national_total", "city", "rural", "big_city", "small_medium_city", "ordinary_rural", "poor_rural", "unit"}).
		AddRow(1, "蛋白质", "男", 30, "成年人", 70.0, 75.0, 65.0, 80.0, 70.0, 60.0, 55.0, "g")

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `nutrient_average` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_average`.`id` LIMIT ?")).
		WithArgs("男", 30, "成年人", "蛋白质", 1).
		WillReturnRows(rows)

	result, err := repo.FindAverage("男", 30, "成年人", "蛋白质")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "男", result.Gender)
	assert.Equal(t, 30, result.Age)
	assert.Equal(t, "成年人", result.Crowd)
	assert.Equal(t, "蛋白质", result.NutrientName)
	assert.Equal(t, 70.0, result.NationalTotal)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestNutrientRepository_FindAverage_NotFound(t *testing.T) {
	db, mock := setupMockDB(t)
	repo := NewNutrientRepository(db)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `nutrient_average` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_average`.`id` LIMIT ?")).
		WithArgs("男", 30, "成年人", "不存在的营养素", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "nutrient_name", "gender", "age", "crowd", "national_total", "city", "rural", "big_city", "small_medium_city", "ordinary_rural", "poor_rural", "unit"}))

	result, err := repo.FindAverage("男", 30, "成年人", "不存在的营养素")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, gorm.ErrRecordNotFound, err)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestNutrientRepository_FindAverage_DatabaseError(t *testing.T) {
	db, mock := setupMockDB(t)
	repo := NewNutrientRepository(db)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `nutrient_average` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_average`.`id` LIMIT ?")).
		WithArgs("男", 30, "成年人", "蛋白质", 1).
		WillReturnError(gorm.ErrInvalidDB)

	result, err := repo.FindAverage("男", 30, "成年人", "蛋白质")

	assert.Error(t, err)
	assert.Nil(t, result)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestNutrientRepository_FindVariation_Success(t *testing.T) {
	db, mock := setupMockDB(t)
	repo := NewNutrientRepository(db)

	rows := sqlmock.NewRows([]string{"id", "age", "crowd", "gender", "nutrient_name", "sd_numeric", "sd_unit", "cv_value"}).
		AddRow(1, 30, "成年人", "男", "蛋白质", 10.5, "g", 15.0)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `nutrient_variation` WHERE gender = ? AND age = ? AND nutrient_name = ? ORDER BY `nutrient_variation`.`id` LIMIT ?")).
		WithArgs("男", 30, "蛋白质", 1).
		WillReturnRows(rows)

	result, err := repo.FindVariation("男", 30, "成年人", "蛋白质")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "男", result.Gender)
	assert.Equal(t, 30, result.Age)
	assert.Equal(t, "蛋白质", result.NutrientName)
	assert.Equal(t, 15.0, result.CvValue)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestNutrientRepository_FindVariation_NotFound(t *testing.T) {
	db, mock := setupMockDB(t)
	repo := NewNutrientRepository(db)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `nutrient_variation` WHERE gender = ? AND age = ? AND nutrient_name = ? ORDER BY `nutrient_variation`.`id` LIMIT ?")).
		WithArgs("男", 30, "不存在的营养素", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "age", "crowd", "gender", "nutrient_name", "sd_numeric", "sd_unit", "cv_value"}))

	result, err := repo.FindVariation("男", 30, "成年人", "不存在的营养素")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, gorm.ErrRecordNotFound, err)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestNutrientRepository_FindVariation_DatabaseError(t *testing.T) {
	db, mock := setupMockDB(t)
	repo := NewNutrientRepository(db)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `nutrient_variation` WHERE gender = ? AND age = ? AND nutrient_name = ? ORDER BY `nutrient_variation`.`id` LIMIT ?")).
		WithArgs("男", 30, "蛋白质", 1).
		WillReturnError(gorm.ErrInvalidDB)

	result, err := repo.FindVariation("男", 30, "成年人", "蛋白质")

	assert.Error(t, err)
	assert.Nil(t, result)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestNutrientRepository_FindAverage_DifferentGenders(t *testing.T) {
	db, mock := setupMockDB(t)
	repo := NewNutrientRepository(db)

	rows := sqlmock.NewRows([]string{"id", "nutrient_name", "gender", "age", "crowd", "national_total", "city", "rural", "big_city", "small_medium_city", "ordinary_rural", "poor_rural", "unit"}).
		AddRow(2, "蛋白质", "女", 25, "成年人", 55.0, 60.0, 50.0, 65.0, 55.0, 45.0, 40.0, "g")

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `nutrient_average` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_average`.`id` LIMIT ?")).
		WithArgs("女", 25, "成年人", "蛋白质", 1).
		WillReturnRows(rows)

	result, err := repo.FindAverage("女", 25, "成年人", "蛋白质")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "女", result.Gender)
	assert.Equal(t, 25, result.Age)
	assert.Equal(t, 55.0, result.NationalTotal)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestNutrientRepository_FindAverage_DifferentAges(t *testing.T) {
	db, mock := setupMockDB(t)
	repo := NewNutrientRepository(db)

	testCases := []struct {
		age         int
		expectedAvg float64
	}{
		{1, 20.0},
		{18, 60.0},
		{60, 65.0},
		{120, 50.0},
	}

	for _, tc := range testCases {
		rows := sqlmock.NewRows([]string{"id", "nutrient_name", "gender", "age", "crowd", "national_total", "city", "rural", "big_city", "small_medium_city", "ordinary_rural", "poor_rural", "unit"}).
			AddRow(1, "蛋白质", "男", tc.age, "成年人", tc.expectedAvg, 0, 0, 0, 0, 0, 0, "g")

		mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `nutrient_average` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_average`.`id` LIMIT ?")).
			WithArgs("男", tc.age, "成年人", "蛋白质", 1).
			WillReturnRows(rows)

		result, err := repo.FindAverage("男", tc.age, "成年人", "蛋白质")

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, tc.age, result.Age)
		assert.Equal(t, tc.expectedAvg, result.NationalTotal)
	}

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestNutrientRepository_FindVariation_DifferentCvValues(t *testing.T) {
	db, mock := setupMockDB(t)
	repo := NewNutrientRepository(db)

	testCases := []struct {
		nutrientName string
		cvValue      float64
	}{
		{"能量", 20.0},
		{"蛋白质", 15.0},
		{"维生素A", 50.0},
		{"维生素C", 35.0},
	}

	for _, tc := range testCases {
		rows := sqlmock.NewRows([]string{"id", "age", "crowd", "gender", "nutrient_name", "sd_numeric", "sd_unit", "cv_value"}).
			AddRow(1, 30, "成年人", "男", tc.nutrientName, 10.0, "g", tc.cvValue)

		mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `nutrient_variation` WHERE gender = ? AND age = ? AND nutrient_name = ? ORDER BY `nutrient_variation`.`id` LIMIT ?")).
			WithArgs("男", 30, tc.nutrientName, 1).
			WillReturnRows(rows)

		result, err := repo.FindVariation("男", 30, "成年人", tc.nutrientName)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, tc.nutrientName, result.NutrientName)
		assert.Equal(t, tc.cvValue, result.CvValue)
	}

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestNewNutrientRepository(t *testing.T) {
	db, _ := setupMockDB(t)
	repo := NewNutrientRepository(db)

	assert.NotNil(t, repo)
}

func BenchmarkNutrientRepository_FindAverage(b *testing.B) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		b.Fatalf("failed to create sqlmock: %v", err)
	}

	gormDB, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	if err != nil {
		b.Fatalf("failed to open gorm connection: %v", err)
	}

	repo := NewNutrientRepository(gormDB)

	rows := sqlmock.NewRows([]string{"id", "nutrient_name", "gender", "age", "crowd", "national_total", "city", "rural", "big_city", "small_medium_city", "ordinary_rural", "poor_rural", "unit"}).
		AddRow(1, "蛋白质", "男", 30, "成年人", 70.0, 0, 0, 0, 0, 0, 0, "g")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `nutrient_average` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_average`.`id` LIMIT ?")).
			WithArgs("男", 30, "成年人", "蛋白质", 1).
			WillReturnRows(rows)

		_, _ = repo.FindAverage("男", 30, "成年人", "蛋白质")
	}
}

func BenchmarkNutrientRepository_FindVariation(b *testing.B) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		b.Fatalf("failed to create sqlmock: %v", err)
	}

	gormDB, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	if err != nil {
		b.Fatalf("failed to open gorm connection: %v", err)
	}

	repo := NewNutrientRepository(gormDB)

	rows := sqlmock.NewRows([]string{"id", "age", "crowd", "gender", "nutrient_name", "sd_numeric", "sd_unit", "cv_value"}).
		AddRow(1, 30, "成年人", "男", "蛋白质", 10.5, "g", 15.0)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `nutrient_variation` WHERE gender = ? AND age = ? AND nutrient_name = ? ORDER BY `nutrient_variation`.`id` LIMIT ?")).
			WithArgs("男", 30, "蛋白质", 1).
			WillReturnRows(rows)

		_, _ = repo.FindVariation("男", 30, "成年人", "蛋白质")
	}
}
