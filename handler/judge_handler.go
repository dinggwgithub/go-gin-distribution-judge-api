package handler

import (
	"distribution-judge-from-db/model"
	"distribution-judge-from-db/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type JudgeHandler struct {
	judgeService service.JudgeService
}

func NewJudgeHandler(judgeService service.JudgeService) *JudgeHandler {
	return &JudgeHandler{judgeService: judgeService}
}

// JudgeDistribution 判断分布形态
// @Summary 判断营养素摄入量分布形态
// @Description 根据性别、年龄和营养素名称，从数据库获取数据并判断分布形态（年龄需>=18岁）
// @Tags 分布形态判断
// @Accept json
// @Produce json
// @Param request body model.JudgeRequest true "请求参数"
// @Success 200 {object} model.JudgeResponse{data=model.DistributionResult} "成功响应"
// @Failure 400 {object} model.JudgeResponse "请求参数错误"
// @Failure 500 {object} model.JudgeResponse "服务器内部错误"
// @Router /distribution/judge [post]
func (h *JudgeHandler) JudgeDistribution(c *gin.Context) {
	var req model.JudgeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.JudgeResponse{
			Code:    400,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	result, err := h.judgeService.Judge(&req)
	if err != nil {
		if err.Error() == "缺少变异数据" {
			c.JSON(http.StatusOK, model.JudgeResponse{
				Code:    200,
				Message: "缺少变异数据",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, model.JudgeResponse{
			Code:    500,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.JudgeResponse{
		Code:    200,
		Message: "success",
		Data:    result,
	})
}
