package response

import (
	"net/http"

	"github.com/gin-gonic/gin"

	bizErr "go-backend/internal/pkg/errors"
)

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"msg"`
	Data    interface{} `json:"data,omitempty"`
	TraceID string      `json:"trace_id,omitempty"`
}

// ListResponse 分页列表响应
type ListResponse struct {
	List     interface{} `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

// Success 返回成功响应
func Success(c *gin.Context, data interface{}) {
	traceID, _ := c.Get("trace_id")
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    data,
		TraceID: traceIDStr(traceID),
	})
}

// SuccessPage 返回分页成功响应
func SuccessPage(c *gin.Context, list *ListResponse) {
	traceID, _ := c.Get("trace_id")
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    list,
		TraceID: traceIDStr(traceID),
	})
}

// Error 返回错误响应
func Error(c *gin.Context, httpCode int, err error) {
	traceID, _ := c.Get("trace_id")
	resp := Response{
		Code:    httpCode,
		Message: err.Error(),
		TraceID: traceIDStr(traceID),
	}

	if e, ok := err.(*bizErr.Error); ok {
		resp.Code = e.Code
		resp.Message = e.Message
	}

	c.JSON(httpCode, resp)
}

// ParamError 返回参数错误响应
func ParamError(c *gin.Context, message string) {
	traceID, _ := c.Get("trace_id")
	c.JSON(http.StatusBadRequest, Response{
		Code:    bizErr.ErrInvalidParam.Code,
		Message: message,
		TraceID: traceIDStr(traceID),
	})
}

// HandleBusinessError 统一处理业务错误并映射到 HTTP 状态码
// 根据业务需要在此扩展错误码到 HTTP 状态码的映射
func HandleBusinessError(c *gin.Context, err error) {
	if e, ok := err.(*bizErr.Error); ok {
		switch e.Code {
		case bizErr.ErrNotFound.Code:
			Error(c, http.StatusNotFound, err)
		case bizErr.ErrUnauthorized.Code, bizErr.ErrTokenExpired.Code, bizErr.ErrTokenInvalid.Code:
			Error(c, http.StatusUnauthorized, err)
		case bizErr.ErrForbidden.Code:
			Error(c, http.StatusForbidden, err)
		case bizErr.ErrInvalidParam.Code:
			Error(c, http.StatusBadRequest, err)
		default:
			Error(c, http.StatusInternalServerError, err)
		}
		return
	}
	Error(c, http.StatusInternalServerError, bizErr.ErrInternal)
}

func traceIDStr(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
