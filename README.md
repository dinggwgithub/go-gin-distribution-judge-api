# go-gin-distribution-judge-api

基于 Go + Gin 的后端 API 服务，通过查询数据库中的营养素平均摄入量和变异系数，判断摄入量分布形态，包含 Swagger 文档及完整的测试套件。

## 功能特性

- **分布形态判断**：基于正态假设计算 P5、P50、P95 分位数，通过 R1、R2、R3 比值判断分布形态
- **支持多种分布类型**：
  - 高度正偏态 (R3 < 0.4)
  - 中度正偏态 (0.4 ≤ R3 < 0.6)
  - 轻度正偏态 (0.6 ≤ R3 < 0.8)
  - 近似对称/正态分布 (0.8 ≤ R3 < 1.2)
  - 轻度负偏态 (1.2 ≤ R3 < 1.4)
  - 中度负偏态 (1.4 ≤ R3 < 1.6)
  - 高度负偏态 (R3 ≥ 1.6)
- **RESTful API**：基于 Gin 框架构建
- **Swagger 文档**：自动生成 API 文档
- **完整测试覆盖**：单元测试、集成测试、基准测试

## 技术栈

- **Go 1.25+**
- **Gin**：Web 框架
- **GORM**：ORM 框架
- **MySQL**：数据库
- **Swagger**：API 文档
- **Testify**：测试框架
- **SQLMock**：数据库 Mock 测试

## 项目结构

```
.
├── config/                 # 配置
│   └── db.go              # 数据库连接配置
├── docs/                  # Swagger 文档
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── handler/               # HTTP 处理器层
│   ├── judge_handler.go
│   └── judge_handler_test.go
├── model/                 # 数据模型层
│   ├── nutrient.go
│   └── nutrient_test.go
├── repository/            # 数据访问层
│   ├── nutrient_repository.go
│   └── nutrient_repository_test.go
├── service/               # 业务逻辑层
│   ├── judge_service.go
│   └── judge_service_test.go
├── integration_test.go    # 集成测试
├── main.go               # 应用入口
├── go.mod
├── go.sum
└── README.md
```

## 快速开始

### 环境要求

- Go 1.25 或更高版本
- MySQL 8.0+

### 安装依赖

```bash
go mod download
```

### 数据库配置

修改 `config/db.go` 中的数据库连接信息：

```go
dsn := "root:123456@tcp(127.0.0.1:3306)/recipe_system?charset=utf8mb4&parseTime=True&loc=Local"
```

### 运行应用

```bash
go run main.go
```

服务将启动在 `http://localhost:8080`

- API 地址：`http://localhost:8080/api/distribution/judge`
- Swagger UI：`http://localhost:8080/swagger/index.html`

## API 使用示例

### 判断分布形态

**请求：**

```bash
curl -X POST http://localhost:8080/api/distribution/judge \
  -H "Content-Type: application/json" \
  -d '{
    "gender": "男",
    "age": 30,
    "crowd": "成年人",
    "nutrient_name": "蛋白质"
  }'
```

**响应：**

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "p5": 52.73,
    "p50": 70.0,
    "p95": 87.27,
    "r1": 0.2467,
    "r2": 0.2467,
    "r3": 1.0,
    "distribution_type": "近似对称（正态分布）"
  }
}
```

## 测试

项目包含完整的测试套件，覆盖单元测试、集成测试和基准测试。

### 运行所有测试

```bash
go test -v ./...
```

### 运行单元测试

```bash
# Service 层测试
go test -v ./service/...

# Handler 层测试
go test -v ./handler/...

# Repository 层测试
go test -v ./repository/...

# Model 层测试
go test -v ./model/...
```

### 运行集成测试

集成测试需要连接真实数据库：

```bash
go test -v -run TestIntegration ./...
```

跳过集成测试：

```bash
set SKIP_INTEGRATION_TESTS=true
go test -v ./...
```

### 运行基准测试

```bash
# 运行所有基准测试
go test -bench=. -benchmem ./...

# 仅运行 Service 层基准测试
go test -bench=. -benchmem ./service/...

# 运行特定基准测试
go test -bench=BenchmarkJudge -benchmem ./service/...
```

### 生成测试覆盖率报告

```bash
# 生成覆盖率报告
go test -coverprofile=coverage.out ./...

# 查看覆盖率报告
go tool cover -func=coverage.out

# 生成 HTML 报告
go tool cover -html=coverage.out -o coverage.html
```

## 测试详情

### 1. Service 层测试 (`service/judge_service_test.go`)

- **正常场景测试**：验证标准计算流程
- **边界条件测试**：
  - 变异系数为 0
  - 变异系数极大（500%）
  - 均值为 0
  - 变异系数极小（0.1%）
- **错误处理测试**：
  - 查询平均摄入量失败
  - 查询变异系数失败
- **分布形态测试**：
  - 正偏态分布
  - 负偏态分布
  - 正态分布
- **工具函数测试**：四舍五入函数
- **基准测试**：Judge 方法、分布形态判断、四舍五入

### 2. Handler 层测试 (`handler/judge_handler_test.go`)

- **成功请求测试**：验证正常 HTTP 请求处理
- **参数验证测试**：
  - 缺少必填字段（gender、age、crowd、nutrient_name）
  - 年龄范围验证（1-120）
  - 无效 JSON 格式
  - 空请求体
- **错误响应测试**：
  - 服务层错误（数据不存在、缺少变异数据、数据库错误）
- **边界值测试**：
  - 年龄最小值（1）
  - 年龄最大值（120）
- **多场景测试**：
  - 不同人群类型
  - 不同营养素
- **基准测试**：HTTP 请求处理性能

### 3. Repository 层测试 (`repository/nutrient_repository_test.go`)

使用 SQLMock 进行数据库 Mock 测试：

- **成功查询测试**：
  - 查询平均摄入量
  - 查询变异系数
- **错误场景测试**：
  - 记录不存在
  - 数据库连接错误
  - 查询超时
- **多维度测试**：
  - 不同性别
  - 不同年龄
  - 不同人群
  - 不同营养素
- **边界值测试**：
  - 均值为 0
  - 变异系数为 0
  - 极大值
  - 小数值
- **基准测试**：查询性能

### 4. Model 层测试 (`model/nutrient_test.go`)

- **请求验证测试**：
  - 有效请求验证
  - 必填字段验证
  - 年龄范围验证（1-120）
  - 边界值测试
- **多场景验证**：
  - 不同性别
  - 不同人群
  - 不同营养素
- **JSON 处理测试**：
  - JSON 绑定
  - 序列化/反序列化
- **结构体验证**：
  - NutrientAverage
  - NutrientVariation
  - DistributionResult
  - JudgeResponse
- **基准测试**：验证和 JSON 处理性能

### 5. 集成测试 (`integration_test.go`)

完整的端到端测试：

- **正常流程测试**：从 HTTP 请求到数据库查询再到响应
- **多维度测试**：
  - 不同性别
  - 不同年龄
  - 不同营养素
- **错误场景测试**：
  - 无效请求参数
  - 不存在的营养素
  - 不存在的人群
  - 无效 JSON
  - 空请求体
- **性能测试**：
  - 响应时间测试
  - 并发请求测试
- **分布形态验证**：验证各种分布形态的检测
- **完整工作流测试**：验证整个调用链
- **基准测试**：端到端请求性能

## 核心算法说明

### 分位数计算

基于正态分布假设：

```
标准差 = 均值 × 变异系数
P50 = 均值
P5 = 均值 - 1.645 × 标准差
P95 = 均值 + 1.645 × 标准差
```

### 分布形态判断

```
R1 = (P50 - P5) / P50
R2 = (P95 - P50) / P50
R3 = R2 / R1
```

根据 R3 的值判断分布形态：
- R3 < 0.4：高度正偏态
- 0.4 ≤ R3 < 0.6：中度正偏态
- 0.6 ≤ R3 < 0.8：轻度正偏态
- 0.8 ≤ R3 < 1.2：近似对称（正态分布）
- 1.2 ≤ R3 < 1.4：轻度负偏态
- 1.4 ≤ R3 < 1.6：中度负偏态
- R3 ≥ 1.6：高度负偏态

## 数据库表结构

### nutrient_averages 表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | uint | 主键 |
| gender | varchar(10) | 性别 |
| age | int | 年龄 |
| crowd | varchar(50) | 人群类型 |
| nutrient_name | varchar(100) | 营养素名称 |
| average | float | 平均摄入量 |

### nutrient_variations 表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | uint | 主键 |
| gender | varchar(10) | 性别 |
| age | int | 年龄 |
| crowd | varchar(50) | 人群类型 |
| nutrient_name | varchar(100) | 营养素名称 |
| variation_coef | float | 变异系数 |

## 贡献指南

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add some amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 创建 Pull Request

## 许可证

[MIT](LICENSE)
