package model

// NutrientAverage 营养素平均摄入量表
type NutrientAverage struct {
	ID           uint    `gorm:"primaryKey" json:"id"`
	Gender       string  `gorm:"column:gender;type:varchar(10)" json:"gender"`
	Age          int     `gorm:"column:age" json:"age"`
	Crowd        string  `gorm:"column:crowd;type:varchar(50)" json:"crowd"`
	NutrientName string  `gorm:"column:nutrient_name;type:varchar(100)" json:"nutrient_name"`
	Average      float64 `gorm:"column:national_total" json:"average"` // 映射到 national_total 字段
}

// TableName 指定表名
func (NutrientAverage) TableName() string {
	return "nutrient_average"
}

// NutrientVariation 营养素变异系数表
type NutrientVariation struct {
	ID            uint    `gorm:"primaryKey" json:"id"`
	Gender        string  `gorm:"column:gender;type:varchar(10)" json:"gender"`
	Age           int     `gorm:"column:age" json:"age"`
	Crowd         string  `gorm:"column:crowd;type:varchar(50)" json:"crowd"`
	NutrientName  string  `gorm:"column:nutrient_name;type:varchar(100)" json:"nutrient_name"`
	VariationCoef float64 `gorm:"column:cv_value" json:"variation_coef"` // 映射到 cv_value 字段（单位：%）
}

// TableName 指定表名
func (NutrientVariation) TableName() string {
	return "nutrient_variation"
}

// JudgeRequest 分布形态判断请求参数
type JudgeRequest struct {
	Gender       string `json:"gender" binding:"required" example:"男"`
	Age          int    `json:"age" binding:"required,min=1,max=120" example:"30"`
	NutrientName string `json:"nutrient_name" binding:"required" example:"蛋白质"`
}

// JudgeResponse 分布形态判断响应
type JudgeResponse struct {
	Code    int         `json:"code" example:"200"`
	Message string      `json:"message" example:"success"`
	Data    interface{} `json:"data,omitempty"`
}

// DistributionResult 分布形态计算结果
type DistributionResult struct {
	P5               float64 `json:"p5" example:"50.5"`
	P50              float64 `json:"p50" example:"70.2"`
	P95              float64 `json:"p95" example:"95.8"`
	R1               float64 `json:"r1" example:"0.35"`
	R2               float64 `json:"r2" example:"0.65"`
	R3               float64 `json:"r3" example:"1.35"`
	DistributionType string  `json:"distribution_type" example:"正态分布"`
}
