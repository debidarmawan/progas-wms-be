package repository

import (
	"errors"
	"progas-wms-be/global"
	"progas-wms-be/helper"
	"progas-wms-be/model"

	"gorm.io/gorm"
)

type MasterItemRepository interface {
	FindAll(page, limit int, search, sortBy, sortOrder, itemType, gasType, itemKind string, isSerialized *bool) ([]model.MasterItem, int64, global.ErrorResponse)
	FindById(id string) (*model.MasterItem, global.ErrorResponse)
	FindBySKU(sku string) (*model.MasterItem, global.ErrorResponse)
	CountByUomId(uomId string) (int64, global.ErrorResponse)
	Create(tx helper.Tx, item *model.MasterItem) global.ErrorResponse
	Update(tx helper.Tx, item *model.MasterItem) global.ErrorResponse
}

type masterItemRepository struct {
	db *gorm.DB
}

func NewMasterItemRepository(db *gorm.DB) MasterItemRepository {
	return &masterItemRepository{db: db}
}

func (r *masterItemRepository) dbFromTx(tx helper.Tx) *gorm.DB {
	if tx != nil {
		return tx.Get()
	}
	return r.db
}

func (r *masterItemRepository) FindAll(page, limit int, search, sortBy, sortOrder, itemType, gasType, itemKind string, isSerialized *bool) ([]model.MasterItem, int64, global.ErrorResponse) {
	var items []model.MasterItem
	var total int64

	query := r.db.Model(&model.MasterItem{})
	if helper.HasSearch(search) {
		pattern := helper.SearchPattern(search)
		query = query.Where("name LIKE ? OR sku LIKE ? OR gas_type LIKE ?", pattern, pattern, pattern)
	}
	if itemType != "" {
		query = query.Where("item_type = ?", itemType)
	}
	if itemKind != "" {
		query = query.Where("item_kind = ?", itemKind)
	}
	if helper.HasSearch(gasType) {
		query = query.Where("gas_type LIKE ?", helper.SearchPattern(gasType))
	}
	if isSerialized != nil {
		query = query.Where("is_serialized = ?", *isSerialized)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, global.InternalServerError(err)
	}

	offset := (page - 1) * limit
	sortColumns := map[string]string{
		"sku":       "sku",
		"name":      "name",
		"hna_price": "hna_price",
	}
	sortColumn, ok := sortColumns[sortBy]
	if !ok {
		sortColumn = "name"
	}
	if sortOrder != "desc" {
		sortOrder = "asc"
	}
	if err := query.Preload("Uom").Order(sortColumn + " " + sortOrder).Offset(offset).Limit(limit).Find(&items).Error; err != nil {
		return nil, 0, global.InternalServerError(err)
	}
	return items, total, nil
}

func (r *masterItemRepository) FindById(id string) (*model.MasterItem, global.ErrorResponse) {
	var item model.MasterItem
	if err := r.db.Preload("Uom").Where("id = ?", id).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, global.NotFoundError("Master item not found")
		}
		return nil, global.InternalServerError(err)
	}
	return &item, nil
}

func (r *masterItemRepository) CountByUomId(uomId string) (int64, global.ErrorResponse) {
	var total int64
	if err := r.db.Model(&model.MasterItem{}).Where("uom_id = ?", uomId).Count(&total).Error; err != nil {
		return 0, global.InternalServerError(err)
	}
	return total, nil
}

func (r *masterItemRepository) FindBySKU(sku string) (*model.MasterItem, global.ErrorResponse) {
	var item model.MasterItem
	if err := r.db.Where("sku = ?", sku).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, global.NotFoundError("Master item not found")
		}
		return nil, global.InternalServerError(err)
	}
	return &item, nil
}

func (r *masterItemRepository) Create(tx helper.Tx, item *model.MasterItem) global.ErrorResponse {
	if err := r.dbFromTx(tx).Create(item).Error; err != nil {
		return global.InternalServerError(err)
	}
	return nil
}

func (r *masterItemRepository) Update(tx helper.Tx, item *model.MasterItem) global.ErrorResponse {
	if err := r.dbFromTx(tx).Save(item).Error; err != nil {
		return global.InternalServerError(err)
	}
	return nil
}
