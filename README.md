# go-gin-distribution-judge-api
基于Go+Gin的后端API服务，通过查询数据库中的营养素平均摄入量和变异系数，判断摄入量分布形态，包含Swagger文档及请求示例。

## 修复记录

### 问题1：400错误 - Crowd 参数验证失败
**现象**：调用接口时返回 `Key: 'JudgeRequest.Crowd' Error:Field validation for 'Crowd' failed on the 'required' tag`

**原因**：
- `model/JudgeRequest` 结构体中 `Crowd` 字段被标记为 `binding:"required"`，但实际业务场景中不需要该参数。
- 数据库查询时 `crowd` 字段不是必需的查询条件。

**修复方案**：
- 删除 `JudgeRequest` 结构体中的 `Crowd` 字段
- 更新 repository、service 层代码，移除 `crowd` 参数传递

### 问题2：500错误 - 19岁无法查询数据
**现象**：查询19岁数据时返回 `未找到该人群该营养素的平均摄入数据`

**原因**：
- 数据库中的年龄数据是**分组存储**的：2, 4, 7, 11, 14, 18, 30, 45, 60, 70
- 原代码使用**精确匹配** `age = ?`，19岁不在分组中导致查询失败

**修复方案**：
- 在 `repository` 层新增 `getAgeGroup()` 函数，实现年龄范围匹配
- 18-29岁都匹配到18岁分组，其他年龄段同理

## API 接口

### POST /api/distribution/judge
判断营养素摄入量分布形态

**请求参数**：
```json
{
  "age": 19,
  "gender": "男",
  "nutrient_name": "维生素C"
}
```

**年龄分组规则**：
- <4岁 → 2岁分组
- 4-6岁 → 4岁分组
- 7-10岁 → 7岁分组
- 11-13岁 → 11岁分组
- 14-17岁 → 14岁分组
- **18-29岁 → 18岁分组** （19岁命中此分组）
- 30-44岁 → 30岁分组
- 45-59岁 → 45岁分组
- 60-69岁 → 60岁分组
- ≥70岁 → 70岁分组
