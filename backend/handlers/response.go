package handlers

import (
	"errors"
	"my-app/logger"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Response struct {
	Code int         `json:"code"`
	Data interface{} `json:"data,omitempty"`
}

type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func SuccessResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{Code: 0, Data: data})
}

func SuccessNoData(c *gin.Context) {
	c.JSON(http.StatusOK, Response{Code: 0})
}

func ErrorResponseWithCode(c *gin.Context, httpStatus, code int, message string) {
	c.JSON(httpStatus, ErrorResponse{Code: code, Message: message})
}

func BadRequest(c *gin.Context, message string) {
	ErrorResponseWithCode(c, http.StatusBadRequest, 400, message)
}

func NotFound(c *gin.Context, message string) {
	ErrorResponseWithCode(c, http.StatusNotFound, 404, message)
}

func InternalError(c *gin.Context, message string) {
	ErrorResponseWithCode(c, http.StatusInternalServerError, 500, message)
}

func ParseID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		BadRequest(c, "无效的ID")
		return 0, false
	}
	return uint(id), true
}

func HandleServiceError(c *gin.Context, err error, operation string) {
	logger.Errorf("%s失败: %v", operation, err)

	errMsg := err.Error()

	if strings.Contains(errMsg, "不存在") {
		NotFound(c, errMsg)
	} else if errors.Is(err, gorm.ErrRecordNotFound) {
		NotFound(c, "记录不存在")
	} else if strings.Contains(errMsg, "已存在") {
		BadRequest(c, errMsg)
	} else if strings.Contains(errMsg, "无效") || strings.Contains(errMsg, "错误") {
		BadRequest(c, errMsg)
	} else {
		InternalError(c, errMsg)
	}
}
