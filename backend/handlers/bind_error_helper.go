package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

func HumanizeBindError(err error, fieldNameMap map[string]string) string {
	if err == nil {
		return "参数错误"
	}

	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		messages := make([]string, 0, len(validationErrs))
		for _, fieldErr := range validationErrs {
			fieldName := fieldErr.Field()
			if customName, ok := fieldNameMap[fieldName]; ok && customName != "" {
				fieldName = customName
			}
			messages = append(messages, humanizeFieldError(fieldName, fieldErr.Tag(), fieldErr.Param()))
		}
		return "参数错误: " + strings.Join(messages, "；")
	}

	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return "参数错误: 请求体不是合法 JSON，请检查逗号、引号和括号"
	}

	if strings.Contains(err.Error(), "cannot unmarshal") {
		return "参数错误: 请求体字段类型不正确，请检查字段值类型"
	}

	return "参数错误: 请求体格式不正确，请检查后重试"
}

func humanizeFieldError(fieldName, tag, param string) string {
	switch tag {
	case "required":
		return fmt.Sprintf("%s 为必填项", fieldName)
	case "min":
		return fmt.Sprintf("%s 的最小值/最小长度应为 %s", fieldName, param)
	case "max":
		return fmt.Sprintf("%s 的最大值/最大长度应为 %s", fieldName, param)
	case "oneof":
		return fmt.Sprintf("%s 取值不合法", fieldName)
	case "email":
		return fmt.Sprintf("%s 格式不正确", fieldName)
	default:
		return fmt.Sprintf("%s 校验失败", fieldName)
	}
}
