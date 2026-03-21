package model

// NutrientAverage 营养素平均摄入量表
type NutrientAverage struct {
	ID              uint    `gorm:"primaryKey" json:"id"`
	NutrientName    string  `gorm:"column:nutrient_name;type:varchar(50)" json:"nutrient_name"`
	Gender          string  `gorm:"column:gender;type:varchar(10)" json:"gender"`
	Age             int     `gorm:"column:age" json:"age"`
	Crowd           string  `gorm:"column:crowd;type:varchar(10)" json:"crowd"`
	NationalTotal   float64 `gorm:"column:national_total" json:"national_total"`
	City            float64 `gorm:"column:city" json:"city"`
	Rural           float64 `gorm:"column:rural" json:"rural"`
	BigCity         float64 `gorm:"column:big_city" json:"big_city"`
	SmallMediumCity float64 `gorm:"column:small_medium_city" json:"small_medium_city"`
	OrdinaryRural   float64 `gorm:"column:ordinary_rural" json:"ordinary_rural"`
	PoorRural       float64 `gorm:"column:poor_rural" json:"poor_rural"`
	Unit            string  `gorm:"column:unit;type:varchar(20)" json:"unit"`
}

func (NutrientAverage) TableName() string {
	return "nutrient_average"
}

func (n *NutrientAverage) Average() float64 {
	return n.NationalTotal
}

// NutrientVariation 营养素变异系数表
type NutrientVariation struct {
	ID           uint    `gorm:"primaryKey" json:"id"`
	Age          int     `gorm:"column:age" json:"age"`
	Crowd        string  `gorm:"column:crowd;type:varchar(10)" json:"crowd"`
	Gender       string  `gorm:"column:gender;type:varchar(1)" json:"gender"`
	NutrientName string  `gorm:"column:nutrient_name;type:varchar(50)" json:"nutrient_name"`
	SdNumeric    float64 `gorm:"column:sd_numeric" json:"sd_numeric"`
	SdUnit       string  `gorm:"column:sd_unit;type:varchar(10)" json:"sd_unit"`
	CvValue      float64 `gorm:"column:cv_value" json:"cv_value"`
}

func (NutrientVariation) TableName() string {
	return "nutrient_variation"
}

func (n *NutrientVariation) VariationCoef() float64 {
	return n.CvValue / 100.0
}

// JudgeRequest 分布形态判断请求参数
type JudgeRequest struct {
	Gender       string `json:"gender" binding:"required" example:"男"`
	Age          int    `json:"age" binding:"required,min=1,max=120" example:"30"`
	Crowd        string `json:"crowd" binding:"required" example:"成年人"`
	NutrientName string `json:"nutrient_name" binding:"required" example:"蛋白质"`
}

// JudgeResponse 分布形态判断响应
type JudgeResponse struct {
	Code    int                 `json:"code" example:"200"`
	Message string              `json:"message" example:"success"`
	Data    *DistributionResult `json:"data,omitempty"`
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
