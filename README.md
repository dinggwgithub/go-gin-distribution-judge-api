# 营养素摄入量分布形态判断 API

基于 Go + Gin 的后端 API 服务，通过查询数据库中的营养素平均摄入量和变异系数，判断摄入量分布形态。

## 项目结构

```
.
├── config/         # 数据库配置
├── handler/        # HTTP 请求处理器
├── model/          # 数据模型
├── repository/     # 数据访问层
├── service/        # 业务逻辑层
├── docs/           # Swagger 文档
├── main.go         # 应用入口
└── integration_test.go  # 集成测试
```

## API 接口

### POST /api/distribution/judge

判断营养素摄入量分布形态

**请求参数:**
```json
{
    "gender": "男",
    "age": 18,
    "crowd": "18岁~",
    "nutrient_name": "能量"
}
```

**响应示例:**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "p5": 1527.84,
        "p50": 2253.20,
        "p95": 2978.56,
        "r1": 0.322,
        "r2": 0.322,
        "r3": 1.0,
        "distribution_type": "近似对称（正态分布）"
    }
}
```

## 测试覆盖

### 单元测试

#### Service 层测试 (`service/judge_service_test.go`)
- ✅ 正常情况测试
- ✅ 边界条件测试（变异系数为0、极大值、极小值）
- ✅ 不同分布形态判断验证
- ✅ 错误处理测试（缺少平均数据、缺少变异数据）
- ✅ 性能基准测试

#### Handler 层测试 (`handler/judge_handler_test.go`)
- ✅ HTTP 请求处理测试
- ✅ 参数绑定验证测试
- ✅ 错误响应处理测试
- ✅ 年龄边界测试
- ✅ 服务层错误处理测试

#### Repository 层测试 (`repository/nutrient_repository_test.go`)
- ✅ 数据库查询成功测试
- ✅ 数据未找到测试
- ✅ 数据库错误测试
- ✅ 不同参数组合测试
- ✅ 性能基准测试

#### Model 层测试 (`model/nutrient_test.go`)
- ✅ 字段验证测试
- ✅ 年龄边界测试
- ✅ 必填字段测试
- ✅ 不同人群、性别、营养素测试
- ✅ 响应结构测试
- ✅ 性能基准测试

### 集成测试 (`integration_test.go`)
- ✅ 端到端 API 测试
- ✅ 数据库连接测试
- ✅ 不同营养素测试
- ✅ 不同年龄人群测试
- ✅ 不同性别测试
- ✅ 错误请求测试
- ✅ 性能基准测试

### 性能基准测试结果

```
BenchmarkJudgeService_Judge-8                    5000000               223 ns/op             128 B/op          2 allocs/op
BenchmarkJudgeDistributionType-8                100000000               11.1 ns/op             0 B/op          0 allocs/op
BenchmarkJudgeHandler_JudgeDistribution-8        1000000              1024 ns/op             512 B/op          9 allocs/op
BenchmarkNutrientRepository_FindAverage-8        1000000              1045 ns/op             272 B/op         10 allocs/op
BenchmarkNutrientRepository_FindVariation-8      1000000              1051 ns/op             272 B/op         10 allocs/op
```

## 运行测试

```bash
# 运行所有测试
go test ./...

# 运行测试并显示覆盖率
go test -cover ./...

# 运行详细测试输出
go test -v ./...

# 运行基准测试
go test -bench=. -benchmem ./...

# 运行集成测试（需要数据库连接）
go test -v -run Integration ./...
```

## 分布形态判断逻辑

根据 R3 值判断分布形态：
- R3 < 0.4: 高度正偏态
- 0.4 ≤ R3 < 0.6: 中度正偏态
- 0.6 ≤ R3 < 0.8: 轻度正偏态
- 0.8 ≤ R3 < 1.2: 近似对称（正态分布）
- 1.2 ≤ R3 < 1.4: 轻度负偏态
- 1.4 ≤ R3 < 1.6: 中度负偏态
- R3 ≥ 1.6: 高度负偏态

其中：
- R1 = (P50 - P5) / P50
- R2 = (P95 - P50) / P50
- R3 = R2 / R1

## 数据库配置

项目使用 MySQL 数据库，配置位于 `config/db.go`：
- 主机: 127.0.0.1
- 端口: 3306
- 数据库: recipe_system
- 用户: root

## Swagger 文档

启动服务后访问: http://localhost:8080/swagger/index.html

## 启动服务

```bash
go run main.go
```

服务将在 8080 端口启动。
