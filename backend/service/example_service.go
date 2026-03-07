package service

import (
	"fmt"
	"my-app/dto"
	"my-app/models"
	"my-app/repository"
)

type ExampleService interface {
	List(req *dto.ExampleListRequest) ([]dto.ExampleResponse, int64, error)
	GetByID(id uint) (*dto.ExampleResponse, error)
	Create(req *dto.CreateExampleRequest) (*dto.ExampleResponse, error)
	Update(id uint, req *dto.UpdateExampleRequest) (*dto.ExampleResponse, error)
	Delete(id uint) error
}

type exampleServiceImpl struct {
	repo repository.ExampleRepository
}

func NewExampleService(repo repository.ExampleRepository) ExampleService {
	return &exampleServiceImpl{repo: repo}
}

func (s *exampleServiceImpl) List(req *dto.ExampleListRequest) ([]dto.ExampleResponse, int64, error) {
	offset := req.GetOffset()
	items, total, err := s.repo.FindAll(req.Limit, offset, req.Keyword, req.Status)
	if err != nil {
		return nil, 0, fmt.Errorf("查询列表失败: %w", err)
	}

	result := make([]dto.ExampleResponse, 0, len(items))
	for _, item := range items {
		result = append(result, toExampleResponse(item))
	}
	return result, total, nil
}

func (s *exampleServiceImpl) GetByID(id uint) (*dto.ExampleResponse, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("记录不存在")
	}
	resp := toExampleResponse(*item)
	return &resp, nil
}

func (s *exampleServiceImpl) Create(req *dto.CreateExampleRequest) (*dto.ExampleResponse, error) {
	exists, err := s.repo.ExistsByName(req.Name)
	if err != nil {
		return nil, fmt.Errorf("检查名称失败: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("名称 '%s' 已存在", req.Name)
	}

	status := req.Status
	if status == "" {
		status = "active"
	}

	item := &models.Example{
		Name:        req.Name,
		Description: req.Description,
		Status:      status,
	}
	if err := s.repo.Create(item); err != nil {
		return nil, fmt.Errorf("创建失败: %w", err)
	}

	resp := toExampleResponse(*item)
	return &resp, nil
}

func (s *exampleServiceImpl) Update(id uint, req *dto.UpdateExampleRequest) (*dto.ExampleResponse, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("记录不存在")
	}

	exists, err := s.repo.ExistsByNameExcludeID(req.Name, id)
	if err != nil {
		return nil, fmt.Errorf("检查名称失败: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("名称 '%s' 已存在", req.Name)
	}

	updated := &models.Example{
		Name:        req.Name,
		Description: req.Description,
		Status:      req.Status,
	}
	updated.ID = item.ID
	updated.CreatedAt = item.CreatedAt

	if updated.Status == "" {
		updated.Status = item.Status
	}

	if err := s.repo.Update(updated); err != nil {
		return nil, fmt.Errorf("更新失败: %w", err)
	}

	resp := toExampleResponse(*updated)
	return &resp, nil
}

func (s *exampleServiceImpl) Delete(id uint) error {
	if _, err := s.repo.FindByID(id); err != nil {
		return fmt.Errorf("记录不存在")
	}
	if err := s.repo.Delete(id); err != nil {
		return fmt.Errorf("删除失败: %w", err)
	}
	return nil
}

func toExampleResponse(item models.Example) dto.ExampleResponse {
	return dto.ExampleResponse{
		ID:          item.ID,
		Name:        item.Name,
		Description: item.Description,
		Status:      item.Status,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}
