package handlers

import (
	"my-app/dto"
	"my-app/service"

	"github.com/gin-gonic/gin"
)

type ExampleHandler struct {
	exampleService service.ExampleService
}

func NewExampleHandler(exampleService service.ExampleService) *ExampleHandler {
	return &ExampleHandler{exampleService: exampleService}
}

var exampleFieldNames = map[string]string{
	"Name":        "名称",
	"Description": "描述",
}

func (h *ExampleHandler) List(c *gin.Context) {
	var req dto.ExampleListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		BadRequest(c, HumanizeBindError(err, exampleFieldNames))
		return
	}
	items, total, err := h.exampleService.List(&req)
	if err != nil {
		HandleServiceError(c, err, "查询列表")
		return
	}
	SuccessResponse(c, gin.H{"items": items, "total": total})
}

func (h *ExampleHandler) GetByID(c *gin.Context) {
	id, ok := ParseID(c)
	if !ok {
		return
	}
	item, err := h.exampleService.GetByID(id)
	if err != nil {
		HandleServiceError(c, err, "查询详情")
		return
	}
	SuccessResponse(c, item)
}

func (h *ExampleHandler) Create(c *gin.Context) {
	var req dto.CreateExampleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, HumanizeBindError(err, exampleFieldNames))
		return
	}
	item, err := h.exampleService.Create(&req)
	if err != nil {
		HandleServiceError(c, err, "创建")
		return
	}
	SuccessResponse(c, item)
}

func (h *ExampleHandler) Update(c *gin.Context) {
	id, ok := ParseID(c)
	if !ok {
		return
	}
	var req dto.UpdateExampleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, HumanizeBindError(err, exampleFieldNames))
		return
	}
	item, err := h.exampleService.Update(id, &req)
	if err != nil {
		HandleServiceError(c, err, "更新")
		return
	}
	SuccessResponse(c, item)
}

func (h *ExampleHandler) Delete(c *gin.Context) {
	id, ok := ParseID(c)
	if !ok {
		return
	}
	if err := h.exampleService.Delete(id); err != nil {
		HandleServiceError(c, err, "删除")
		return
	}
	SuccessNoData(c)
}
