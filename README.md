# go-gin-distribution-judge-api
基于Go+Gin的后端API服务，通过查询数据库中的营养素平均摄入量和变异系数，判断摄入量分布形态，包含Swagger文档及请求示例。

## 项目结构

```
├── handler/          # HTTP请求处理层
├── service/          # 业务逻辑层
├── repository/       # 数据访问层
├── model/            # 数据模型层
├── config/           # 配置文件
├── docs/             # Swagger文档
└── tests/            # 测试文件
```

## 测试覆盖

本项目包含完整的测试体系，覆盖以下测试场景：

### 1. 单元测试

#### Service层测试 (`service/judge_service_test.go`)
- 正常业务流程测试
- 边界条件测试：
  - 变异系数为0的情况
  - 均值极大值（1e6）和极小值（接近0）
  - 变异系数极大值和极小值
- 错误场景测试：数据未找到、数据库查询失败
- 分布形态判断逻辑验证：高度正偏态、中度正偏态、轻度正偏态、近似对称、轻度负偏态、中度负偏态、高度负偏态
- 工具函数测试：四舍五入函数

#### Handler层测试 (`handler/judge_handler_test.go`)
- HTTP请求处理测试
- 参数绑定和验证测试
- 错误响应处理测试：
  - 无效JSON格式
  - 缺少必填字段
  - 年龄超出范围
  - 内部服务器错误
  - 空请求体
  - 错误Content-Type
  - 方法不允许

#### Repository层测试 (`repository/nutrient_repository_test.go`)
- 使用sqlmock进行数据库模拟
- 测试场景：
  - 查询成功场景
  - 数据未找到场景
  - 数据库错误场景
  - 空结果集场景

#### Model层测试 (`model/nutrient_test.go`)
- JudgeRequest字段验证测试：
  - 必填字段验证
  - 年龄范围限制（1-120）
  - 字段缺失测试
- 模型结构体完整性测试

### 2. 集成测试 (`integration_test.go`)
测试从HTTP请求到业务逻辑再到响应返回的完整流程：
- 成功响应场景
- 无效请求参数
- 参数验证失败
- 空请求体
- 数据未找到场景
- 响应数据结构验证

### 3. 性能基准测试

核心业务逻辑性能测试结果（基于Intel Core i7-13620H）：

```
BenchmarkJudgeDistribution-16            7,328,091   159.4 ns/op   224 B/op   3 allocs/op
BenchmarkJudgeDistributionParallel-16   16,973,557    66.8 ns/op   224 B/op   3 allocs/op
BenchmarkJudgeDistributionType-16      100,000,000     0.5 ns/op     0 B/op   0 allocs/op
BenchmarkRound-16                       80,426,797    15.1 ns/op     0 B/op   0 allocs/op
```

**性能指标说明：**
- 单线程：每秒可处理约627万次请求
- 高并发：每秒可处理约1500万次请求
- 内存占用极低，无GC压力

## 测试命令

### 运行所有测试
```bash
go test -v ./...
```

### 运行特定包测试
```bash
# Service层测试
go test -v ./service/

# Handler层测试
go test -v ./handler/

# Repository层测试
go test -v ./repository/

# Model层测试
go test -v ./model/

# 集成测试
go test -v -run Integration .
```

### 运行基准测试
```bash
# 运行所有基准测试
go test -bench=. -benchmem ./service/ -run="^$"

# 运行并发基准测试
go test -bench=Parallel -benchmem ./service/ -run="^$"
```

### 测试覆盖率
```bash
# 生成覆盖率报告
go test -coverprofile=coverage.out ./...

# 查看HTML格式覆盖率报告
go tool cover -html=coverage.out
```

## API接口

### 营养素分布形态判断
- **URL**: `/distribution/judge`
- **方法**: `POST`
- **Content-Type**: `application/json`

**请求参数：**
```json
{
    "gender": "男",
    "age": 30,
    "crowd": "成年人",
    "nutrient_name": "蛋白质"
}
```

**响应结果：**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "p5": 52.5,
        "p50": 70.0,
        "p95": 87.5,
        "r1": 0.75,
        "r2": 1.25,
        "r3": 0.6,
        "distribution_type": "中度正偏态"
    }
}
```

## 数据库表结构

项目依赖以下数据库表：

### nutrient_averages
```sql
CREATE TABLE nutrient_averages (
    id INT PRIMARY KEY AUTO_INCREMENT,
    gender VARCHAR(10),
    age INT,
    crowd VARCHAR(50),
    nutrient_name VARCHAR(100),
    average FLOAT
);
```

### nutrient_variations
```sql
CREATE TABLE nutrient_variations (
    id INT PRIMARY KEY AUTO_INCREMENT,
    gender VARCHAR(10),
    age INT,
    crowd VARCHAR(50),
    nutrient_name VARCHAR(100),
    variation_coef FLOAT
);
```

## 启动服务

```bash
go run main.go
```

服务启动后访问：http://localhost:8080/swagger/index.html
