package repository

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func setupMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, func()) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}

	db, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      sqlDB,
		DriverName:                "mysql",
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open gorm db: %v", err)
	}

	cleanup := func() {
		sqlDB.Close()
	}

	return db, mock, cleanup
}

// TestFindAverage_Success 测试成功查询平均摄入量
func TestFindAverage_Success(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewNutrientRepository(db)

	columns := []string{"id", "gender", "age", "crowd", "nutrient_name", "average"}
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM `nutrient_averages` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_averages`.`id` LIMIT ?")).
		WithArgs("男", 30, "成年人", "蛋白质", 1).
		WillReturnRows(sqlmock.NewRows(columns).
			AddRow(1, "男", 30, "成年人", "蛋白质", 70.5))

	result, err := repo.FindAverage("男", 30, "成年人", "蛋白质")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "男", result.Gender)
	assert.Equal(t, 30, result.Age)
	assert.Equal(t, "成年人", result.Crowd)
	assert.Equal(t, "蛋白质", result.NutrientName)
	assert.Equal(t, 70.5, result.Average)

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindAverage_NotFound 测试查询平均摄入量 - 记录不存在
func TestFindAverage_NotFound(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewNutrientRepository(db)

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM `nutrient_averages` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_averages`.`id` LIMIT ?")).
		WithArgs("男", 30, "不存在的人群", "不存在的营养素", 1).
		WillReturnError(gorm.ErrRecordNotFound)

	result, err := repo.FindAverage("男", 30, "不存在的人群", "不存在的营养素")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, gorm.ErrRecordNotFound, err)

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindAverage_DBError 测试查询平均摄入量 - 数据库错误
func TestFindAverage_DBError(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewNutrientRepository(db)

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM `nutrient_averages` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_averages`.`id` LIMIT ?")).
		WithArgs("男", 30, "成年人", "蛋白质", 1).
		WillReturnError(errors.New("connection refused"))

	result, err := repo.FindAverage("男", 30, "成年人", "蛋白质")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "connection refused")

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindVariation_Success 测试成功查询变异系数
func TestFindVariation_Success(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewNutrientRepository(db)

	columns := []string{"id", "gender", "age", "crowd", "nutrient_name", "variation_coef"}
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM `nutrient_variations` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_variations`.`id` LIMIT ?")).
		WithArgs("女", 25, "成年人", "维生素C", 1).
		WillReturnRows(sqlmock.NewRows(columns).
			AddRow(1, "女", 25, "成年人", "维生素C", 0.15))

	result, err := repo.FindVariation("女", 25, "成年人", "维生素C")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "女", result.Gender)
	assert.Equal(t, 25, result.Age)
	assert.Equal(t, "成年人", result.Crowd)
	assert.Equal(t, "维生素C", result.NutrientName)
	assert.Equal(t, 0.15, result.VariationCoef)

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindVariation_NotFound 测试查询变异系数 - 记录不存在
func TestFindVariation_NotFound(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewNutrientRepository(db)

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM `nutrient_variations` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_variations`.`id` LIMIT ?")).
		WithArgs("女", 25, "成年人", "不存在的营养素", 1).
		WillReturnError(gorm.ErrRecordNotFound)

	result, err := repo.FindVariation("女", 25, "成年人", "不存在的营养素")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, gorm.ErrRecordNotFound, err)

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindVariation_DBError 测试查询变异系数 - 数据库错误
func TestFindVariation_DBError(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewNutrientRepository(db)

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM `nutrient_variations` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_variations`.`id` LIMIT ?")).
		WithArgs("女", 25, "成年人", "维生素C", 1).
		WillReturnError(errors.New("database timeout"))

	result, err := repo.FindVariation("女", 25, "成年人", "维生素C")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "database timeout")

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindAverage_DifferentGenders 测试不同性别的查询
func TestFindAverage_DifferentGenders(t *testing.T) {
	testCases := []struct {
		gender string
	}{
		{"男"},
		{"女"},
	}

	for _, tc := range testCases {
		t.Run(tc.gender, func(t *testing.T) {
			db, mock, cleanup := setupMockDB(t)
			defer cleanup()

			repo := NewNutrientRepository(db)

			columns := []string{"id", "gender", "age", "crowd", "nutrient_name", "average"}
			mock.ExpectQuery(regexp.QuoteMeta(
				"SELECT * FROM `nutrient_averages` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_averages`.`id` LIMIT ?")).
				WithArgs(tc.gender, 30, "成年人", "蛋白质", 1).
				WillReturnRows(sqlmock.NewRows(columns).
					AddRow(1, tc.gender, 30, "成年人", "蛋白质", 70.5))

			result, err := repo.FindAverage(tc.gender, 30, "成年人", "蛋白质")

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tc.gender, result.Gender)

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// TestFindAverage_DifferentAges 测试不同年龄的查询
func TestFindAverage_DifferentAges(t *testing.T) {
	testCases := []struct {
		age int
	}{
		{1},
		{5},
		{18},
		{30},
		{50},
		{80},
		{120},
	}

	for _, tc := range testCases {
		t.Run(string(rune(tc.age)), func(t *testing.T) {
			db, mock, cleanup := setupMockDB(t)
			defer cleanup()

			repo := NewNutrientRepository(db)

			columns := []string{"id", "gender", "age", "crowd", "nutrient_name", "average"}
			mock.ExpectQuery(regexp.QuoteMeta(
				"SELECT * FROM `nutrient_averages` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_averages`.`id` LIMIT ?")).
				WithArgs("男", tc.age, "成年人", "蛋白质", 1).
				WillReturnRows(sqlmock.NewRows(columns).
					AddRow(1, "男", tc.age, "成年人", "蛋白质", 70.5))

			result, err := repo.FindAverage("男", tc.age, "成年人", "蛋白质")

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tc.age, result.Age)

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// TestFindAverage_DifferentCrowds 测试不同人群的查询
func TestFindAverage_DifferentCrowds(t *testing.T) {
	testCases := []struct {
		crowd string
	}{
		{"婴幼儿"},
		{"儿童"},
		{"青少年"},
		{"成年人"},
		{"孕妇"},
		{"乳母"},
		{"老年人"},
	}

	for _, tc := range testCases {
		t.Run(tc.crowd, func(t *testing.T) {
			db, mock, cleanup := setupMockDB(t)
			defer cleanup()

			repo := NewNutrientRepository(db)

			columns := []string{"id", "gender", "age", "crowd", "nutrient_name", "average"}
			mock.ExpectQuery(regexp.QuoteMeta(
				"SELECT * FROM `nutrient_averages` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_averages`.`id` LIMIT ?")).
				WithArgs("男", 30, tc.crowd, "蛋白质", 1).
				WillReturnRows(sqlmock.NewRows(columns).
					AddRow(1, "男", 30, tc.crowd, "蛋白质", 70.5))

			result, err := repo.FindAverage("男", 30, tc.crowd, "蛋白质")

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tc.crowd, result.Crowd)

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// TestFindAverage_DifferentNutrients 测试不同营养素的查询
func TestFindAverage_DifferentNutrients(t *testing.T) {
	testCases := []struct {
		nutrient string
		average  float64
	}{
		{"蛋白质", 70.5},
		{"脂肪", 65.0},
		{"碳水化合物", 250.0},
		{"维生素A", 800.0},
		{"维生素C", 100.0},
		{"钙", 800.0},
		{"铁", 15.0},
		{"锌", 12.0},
	}

	for _, tc := range testCases {
		t.Run(tc.nutrient, func(t *testing.T) {
			db, mock, cleanup := setupMockDB(t)
			defer cleanup()

			repo := NewNutrientRepository(db)

			columns := []string{"id", "gender", "age", "crowd", "nutrient_name", "average"}
			mock.ExpectQuery(regexp.QuoteMeta(
				"SELECT * FROM `nutrient_averages` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_averages`.`id` LIMIT ?")).
				WithArgs("男", 30, "成年人", tc.nutrient, 1).
				WillReturnRows(sqlmock.NewRows(columns).
					AddRow(1, "男", 30, "成年人", tc.nutrient, tc.average))

			result, err := repo.FindAverage("男", 30, "成年人", tc.nutrient)

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tc.nutrient, result.NutrientName)
			assert.Equal(t, tc.average, result.Average)

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// TestFindVariation_DifferentVariationCoefs 测试不同变异系数的查询
func TestFindVariation_DifferentVariationCoefs(t *testing.T) {
	testCases := []struct {
		nutrient       string
		variationCoef  float64
	}{
		{"蛋白质", 0.15},
		{"脂肪", 0.20},
		{"碳水化合物", 0.10},
		{"维生素A", 0.25},
		{"维生素C", 0.30},
		{"钙", 0.18},
		{"铁", 0.22},
		{"锌", 0.16},
	}

	for _, tc := range testCases {
		t.Run(tc.nutrient, func(t *testing.T) {
			db, mock, cleanup := setupMockDB(t)
			defer cleanup()

			repo := NewNutrientRepository(db)

			columns := []string{"id", "gender", "age", "crowd", "nutrient_name", "variation_coef"}
			mock.ExpectQuery(regexp.QuoteMeta(
				"SELECT * FROM `nutrient_variations` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_variations`.`id` LIMIT ?")).
				WithArgs("女", 25, "成年人", tc.nutrient, 1).
				WillReturnRows(sqlmock.NewRows(columns).
					AddRow(1, "女", 25, "成年人", tc.nutrient, tc.variationCoef))

			result, err := repo.FindVariation("女", 25, "成年人", tc.nutrient)

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tc.nutrient, result.NutrientName)
			assert.Equal(t, tc.variationCoef, result.VariationCoef)

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// TestFindAverage_ZeroAverage 测试均值为0的情况
func TestFindAverage_ZeroAverage(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewNutrientRepository(db)

	columns := []string{"id", "gender", "age", "crowd", "nutrient_name", "average"}
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM `nutrient_averages` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_averages`.`id` LIMIT ?")).
		WithArgs("男", 30, "成年人", "某种营养素", 1).
		WillReturnRows(sqlmock.NewRows(columns).
			AddRow(1, "男", 30, "成年人", "某种营养素", 0.0))

	result, err := repo.FindAverage("男", 30, "成年人", "某种营养素")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 0.0, result.Average)

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindVariation_ZeroVariation 测试变异系数为0的情况
func TestFindVariation_ZeroVariation(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewNutrientRepository(db)

	columns := []string{"id", "gender", "age", "crowd", "nutrient_name", "variation_coef"}
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM `nutrient_variations` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_variations`.`id` LIMIT ?")).
		WithArgs("女", 25, "成年人", "某种营养素", 1).
		WillReturnRows(sqlmock.NewRows(columns).
			AddRow(1, "女", 25, "成年人", "某种营养素", 0.0))

	result, err := repo.FindVariation("女", 25, "成年人", "某种营养素")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 0.0, result.VariationCoef)

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindAverage_LargeAverage 测试极大均值的情况
func TestFindAverage_LargeAverage(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewNutrientRepository(db)

	columns := []string{"id", "gender", "age", "crowd", "nutrient_name", "average"}
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM `nutrient_averages` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_averages`.`id` LIMIT ?")).
		WithArgs("男", 30, "成年人", "能量", 1).
		WillReturnRows(sqlmock.NewRows(columns).
			AddRow(1, "男", 30, "成年人", "能量", 2500.0))

	result, err := repo.FindAverage("男", 30, "成年人", "能量")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 2500.0, result.Average)

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindVariation_LargeVariation 测试极大变异系数的情况
func TestFindVariation_LargeVariation(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewNutrientRepository(db)

	columns := []string{"id", "gender", "age", "crowd", "nutrient_name", "variation_coef"}
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM `nutrient_variations` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_variations`.`id` LIMIT ?")).
		WithArgs("女", 25, "成年人", "某种营养素", 1).
		WillReturnRows(sqlmock.NewRows(columns).
			AddRow(1, "女", 25, "成年人", "某种营养素", 2.5))

	result, err := repo.FindVariation("女", 25, "成年人", "某种营养素")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 2.5, result.VariationCoef)

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindAverage_DecimalAverage 测试小数值均值的情况
func TestFindAverage_DecimalAverage(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewNutrientRepository(db)

	columns := []string{"id", "gender", "age", "crowd", "nutrient_name", "average"}
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM `nutrient_averages` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_averages`.`id` LIMIT ?")).
		WithArgs("男", 30, "成年人", "铁", 1).
		WillReturnRows(sqlmock.NewRows(columns).
			AddRow(1, "男", 30, "成年人", "铁", 12.345))

	result, err := repo.FindAverage("男", 30, "成年人", "铁")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.InDelta(t, 12.345, result.Average, 0.001)

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindVariation_DecimalVariation 测试小数值变异系数的情况
func TestFindVariation_DecimalVariation(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewNutrientRepository(db)

	columns := []string{"id", "gender", "age", "crowd", "nutrient_name", "variation_coef"}
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM `nutrient_variations` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_variations`.`id` LIMIT ?")).
		WithArgs("女", 25, "成年人", "铁", 1).
		WillReturnRows(sqlmock.NewRows(columns).
			AddRow(1, "女", 25, "成年人", "铁", 0.12345))

	result, err := repo.FindVariation("女", 25, "成年人", "铁")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.InDelta(t, 0.12345, result.VariationCoef, 0.00001)

	assert.NoError(t, mock.ExpectationsWereMet())
}

// BenchmarkFindAverage 基准测试 FindAverage
func BenchmarkFindAverage(b *testing.B) {
	sqlDB, mock, _ := sqlmock.New()
	defer sqlDB.Close()

	db, _ := gorm.Open(mysql.New(mysql.Config{
		Conn:                      sqlDB,
		DriverName:                "mysql",
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})

	repo := NewNutrientRepository(db)

	columns := []string{"id", "gender", "age", "crowd", "nutrient_name", "average"}
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM `nutrient_averages` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_averages`.`id` LIMIT ?")).
		WithArgs("男", 30, "成年人", "蛋白质", 1).
		WillReturnRows(sqlmock.NewRows(columns).
			AddRow(1, "男", 30, "成年人", "蛋白质", 70.5))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = repo.FindAverage("男", 30, "成年人", "蛋白质")
	}
}

// BenchmarkFindVariation 基准测试 FindVariation
func BenchmarkFindVariation(b *testing.B) {
	sqlDB, mock, _ := sqlmock.New()
	defer sqlDB.Close()

	db, _ := gorm.Open(mysql.New(mysql.Config{
		Conn:                      sqlDB,
		DriverName:                "mysql",
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})

	repo := NewNutrientRepository(db)

	columns := []string{"id", "gender", "age", "crowd", "nutrient_name", "variation_coef"}
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM `nutrient_variations` WHERE gender = ? AND age = ? AND crowd = ? AND nutrient_name = ? ORDER BY `nutrient_variations`.`id` LIMIT ?")).
		WithArgs("女", 25, "成年人", "维生素C", 1).
		WillReturnRows(sqlmock.NewRows(columns).
			AddRow(1, "女", 25, "成年人", "维生素C", 0.15))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = repo.FindVariation("女", 25, "成年人", "维生素C")
	}
}
