package repository

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func setupMockDB() (*gorm.DB, sqlmock.Sqlmock, error) {
	db, mock, err := sqlmock.New()
	if err != nil {
		return nil, nil, err
	}

	// 模拟GORM的版本查询
	mock.ExpectQuery("SELECT VERSION()").WillReturnRows(sqlmock.NewRows([]string{"VERSION()"}).AddRow("8.0.0"))

	gormDB, err := gorm.Open(mysql.New(mysql.Config{
		Conn:       db,
		DriverName: "mysql",
	}), &gorm.Config{
		SkipDefaultTransaction: true,
	})
	if err != nil {
		return nil, nil, err
	}

	return gormDB, mock, nil
}

func TestFindAverage_Success(t *testing.T) {
	db, mock, err := setupMockDB()
	assert.NoError(t, err)

	repo := NewNutrientRepository(db)

	rows := sqlmock.NewRows([]string{"id", "gender", "age", "crowd", "nutrient_name", "average"}).
		AddRow(1, "男", 30, "成年人", "蛋白质", 70.0)

	mock.ExpectQuery(".*nutrient_averages.*").
		WillReturnRows(rows)

	result, err := repo.FindAverage("男", 30, "成年人", "蛋白质")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, uint(1), result.ID)
	assert.Equal(t, "男", result.Gender)
	assert.Equal(t, 30, result.Age)
	assert.Equal(t, "成年人", result.Crowd)
	assert.Equal(t, "蛋白质", result.NutrientName)
	assert.Equal(t, 70.0, result.Average)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

func TestFindAverage_NotFound(t *testing.T) {
	db, mock, err := setupMockDB()
	assert.NoError(t, err)

	repo := NewNutrientRepository(db)

	mock.ExpectQuery(".*nutrient_averages.*").
		WillReturnError(gorm.ErrRecordNotFound)

	result, err := repo.FindAverage("男", 99, "未知人群", "未知营养素")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, gorm.ErrRecordNotFound, err)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

func TestFindAverage_DBError(t *testing.T) {
	db, mock, err := setupMockDB()
	assert.NoError(t, err)

	repo := NewNutrientRepository(db)

	mock.ExpectQuery(".*nutrient_averages.*").
		WillReturnError(assert.AnError)

	result, err := repo.FindAverage("男", 30, "成年人", "蛋白质")

	assert.Error(t, err)
	assert.Nil(t, result)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

func TestFindVariation_Success(t *testing.T) {
	db, mock, err := setupMockDB()
	assert.NoError(t, err)

	repo := NewNutrientRepository(db)

	rows := sqlmock.NewRows([]string{"id", "gender", "age", "crowd", "nutrient_name", "variation_coef"}).
		AddRow(1, "男", 30, "成年人", "蛋白质", 0.15)

	mock.ExpectQuery(".*nutrient_variations.*").
		WillReturnRows(rows)

	result, err := repo.FindVariation("男", 30, "成年人", "蛋白质")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, uint(1), result.ID)
	assert.Equal(t, "男", result.Gender)
	assert.Equal(t, 30, result.Age)
	assert.Equal(t, "成年人", result.Crowd)
	assert.Equal(t, "蛋白质", result.NutrientName)
	assert.Equal(t, 0.15, result.VariationCoef)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

func TestFindVariation_NotFound(t *testing.T) {
	db, mock, err := setupMockDB()
	assert.NoError(t, err)

	repo := NewNutrientRepository(db)

	mock.ExpectQuery(".*nutrient_variations.*").
		WillReturnError(gorm.ErrRecordNotFound)

	result, err := repo.FindVariation("男", 99, "未知人群", "未知营养素")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, gorm.ErrRecordNotFound, err)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

func TestFindVariation_DBError(t *testing.T) {
	db, mock, err := setupMockDB()
	assert.NoError(t, err)

	repo := NewNutrientRepository(db)

	mock.ExpectQuery(".*nutrient_variations.*").
		WillReturnError(assert.AnError)

	result, err := repo.FindVariation("男", 30, "成年人", "蛋白质")

	assert.Error(t, err)
	assert.Nil(t, result)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

func TestFindAverage_EmptyResult(t *testing.T) {
	db, mock, err := setupMockDB()
	assert.NoError(t, err)

	repo := NewNutrientRepository(db)

	rows := sqlmock.NewRows([]string{"id", "gender", "age", "crowd", "nutrient_name", "average"})

	mock.ExpectQuery(".*nutrient_averages.*").
		WillReturnRows(rows)

	result, err := repo.FindAverage("女", 25, "儿童", "钙")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, gorm.ErrRecordNotFound, err)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}
