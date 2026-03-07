package repository

import (
	"my-app/models"

	"gorm.io/gorm"
)

type ExampleRepository interface {
	Create(item *models.Example) error
	Update(item *models.Example) error
	Delete(id uint) error
	FindByID(id uint) (*models.Example, error)
	FindAll(limit, offset int, keyword, status string) ([]models.Example, int64, error)
	ExistsByName(name string) (bool, error)
	ExistsByNameExcludeID(name string, id uint) (bool, error)
}

type exampleRepositoryImpl struct {
	db *gorm.DB
}

func NewExampleRepository(db *gorm.DB) ExampleRepository {
	return &exampleRepositoryImpl{db: db}
}

func (r *exampleRepositoryImpl) Create(item *models.Example) error {
	return r.db.Create(item).Error
}

func (r *exampleRepositoryImpl) Update(item *models.Example) error {
	return r.db.Save(item).Error
}

func (r *exampleRepositoryImpl) Delete(id uint) error {
	return r.db.Delete(&models.Example{}, id).Error
}

func (r *exampleRepositoryImpl) FindByID(id uint) (*models.Example, error) {
	var item models.Example
	if err := r.db.First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *exampleRepositoryImpl) FindAll(limit, offset int, keyword, status string) ([]models.Example, int64, error) {
	var items []models.Example
	var count int64

	query := r.db.Model(&models.Example{})

	if keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	if err := query.Order("id DESC").Find(&items).Error; err != nil {
		return nil, 0, err
	}

	return items, count, nil
}

func (r *exampleRepositoryImpl) ExistsByName(name string) (bool, error) {
	var count int64
	err := r.db.Model(&models.Example{}).Where("name = ?", name).Count(&count).Error
	return count > 0, err
}

func (r *exampleRepositoryImpl) ExistsByNameExcludeID(name string, id uint) (bool, error) {
	var count int64
	err := r.db.Model(&models.Example{}).Where("name = ? AND id != ?", name, id).Count(&count).Error
	return count > 0, err
}
