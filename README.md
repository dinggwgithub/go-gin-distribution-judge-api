# go-gin-distribution-judge-api

基于Go+Gin的后端API服务，通过查询数据库中的营养素平均摄入量和变异系数，判断摄入量分布形态，包含Swagger文档及请求示例。

## API 接口

### POST /api/distribution/judge

判断营养素摄入量分布形态。

#### 请求参数

| 字段名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| gender | string | 是 | 性别，可选值："男"、"女" |
| age | int | 是 | 年龄，范围：18-120岁 |
| nutrient_name | string | 是 | 营养素名称，如："维生素C"、"蛋白质"等 |

#### 请求示例

```bash
curl -X 'POST' \
  'http://localhost:8080/api/distribution/judge' \
  -H 'accept: application/json' \
  -H 'Content-Type: application/json' \
  -d '{
  "age": 19,
  "gender": "男",
  "nutrient_name": "维生素C"
}'
```

#### 响应示例

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "p5": 14.88,
    "p50": 74.3,
    "p95": 133.72,
    "r1": 0.7997,
    "r2": 0.7997,
    "r3": 1.0,
    "distribution_type": "近似对称（正态分布）"
  }
}
```

#### 错误码说明

| 状态码 | 说明 |
|--------|------|
| 200 | 成功 |
| 400 | 请求参数错误（如年龄小于18岁） |
| 500 | 服务器内部错误（未找到对应的营养素数据） |

## 年龄映射规则

数据库中的数据按年龄段存储，API会自动将具体年龄映射到对应的年龄段：

- **平均摄入量表（nutrient_average）**：18, 30, 45, 60, 70
- **变异系数表（nutrient_variation）**：18, 50, 65, 80

例如：19岁会被映射到18岁年龄段进行查询。

## 启动服务

```bash
go run main.go
```

服务将在 http://localhost:8080 启动。

## Swagger 文档

启动服务后访问：http://localhost:8080/swagger/index.html
