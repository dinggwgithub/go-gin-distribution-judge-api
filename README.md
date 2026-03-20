# go-gin-distribution-judge-api
基于Go+Gin的后端API服务，通过查询数据库中的营养素平均摄入量和变异系数，判断摄入量分布形态，包含Swagger文档及请求示例。

## API 接口

### 判断分布形态

**请求地址**: `POST /api/distribution/judge`

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| gender | string | 是 | 性别，如"男"、"女" |
| age | int | 是 | 年龄，需>=18岁 |
| nutrient_name | string | 是 | 营养素名称，如"维生素C"、"蛋白质" |

**请求示例**:
```json
{
    "gender": "男",
    "age": 19,
    "nutrient_name": "维生素C"
}
```

**响应示例**:
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "p5": 52.73,
        "p50": 70.0,
        "p95": 87.27,
        "r1": 0.2468,
        "r2": 0.2468,
        "r3": 1.0,
        "distribution_type": "近似对称（正态分布）"
    }
}
```

## 运行项目

```bash
go run main.go
```

## 运行测试

```bash
go test ./...
```

## 生成Swagger文档

```bash
swag init
```
