package repository

import (
	"errors"
	"fmt"
	"progas-wms-be/constant"
	"progas-wms-be/enum"
	"progas-wms-be/global"
	"progas-wms-be/helper"
	"progas-wms-be/model"
	"strings"
	"time"

	"gorm.io/gorm"
)

type CylinderRepository interface {
	FindAll(page, limit int, search, locationType, locationId string) ([]model.Cylinder, int64, global.ErrorResponse)
	FindById(id string) (*model.Cylinder, global.ErrorResponse)
	FindByIdForUpdate(tx helper.Tx, id string) (*model.Cylinder, global.ErrorResponse)
	FindByBarcode(barcode string) (*model.Cylinder, global.ErrorResponse)
	FindByBarcodes(tx helper.Tx, barcodes []string) ([]model.Cylinder, global.ErrorResponse)
	FindHydrotestDue(withinDays int) ([]model.Cylinder, global.ErrorResponse)
	FindOutstandingGroupedByCustomer() (map[string][]model.Cylinder, global.ErrorResponse)
	FindOutstanding() ([]model.Cylinder, global.ErrorResponse)
	FindByVendorId(vendorId string) ([]model.Cylinder, global.ErrorResponse)
	CountByVendorIds(vendorIds []string) (map[string]int64, global.ErrorResponse)
	CountByVendorId(vendorId string) (int64, global.ErrorResponse)
	CountByItemId(itemId string) (int64, global.ErrorResponse)
	CountByItemIds(itemIds []string) (map[string]map[enum.CylinderStatus]int64, global.ErrorResponse)
	Update(tx helper.Tx, cylinder *model.Cylinder) global.ErrorResponse
	UpdateStatusByIds(tx helper.Tx, ids []string, from []enum.CylinderStatus, to enum.CylinderStatus) global.ErrorResponse
	UpdateLocationByIds(tx helper.Tx, ids []string, locationType enum.CylinderLocationType, locationId *string, locationName string) global.ErrorResponse
	SetOutstandingSince(tx helper.Tx, ids []string, since time.Time) global.ErrorResponse
	ClearOutstandingSince(tx helper.Tx, ids []string) global.ErrorResponse
	UpdateMaxDaysById(tx helper.Tx, id string, days int) global.ErrorResponse
	UpdateMaxDaysByItemId(tx helper.Tx, itemId string, days int) (int64, global.ErrorResponse)
	Create(tx helper.Tx, cylinder *model.Cylinder) global.ErrorResponse
	FindForLabels(ids []string, onlyUnlabeled bool, limit int) ([]model.Cylinder, global.ErrorResponse)
	MarkLabelPrinted(tx helper.Tx, ids []string, printedAt time.Time) global.ErrorResponse
}

type cylinderRepository struct {
	db *gorm.DB
}

func NewCylinderRepository(db *gorm.DB) CylinderRepository {
	return &cylinderRepository{db: db}
}

func (r *cylinderRepository) dbFromTx(tx helper.Tx) *gorm.DB {
	if tx != nil {
		return tx.Get()
	}
	return r.db
}

func (r *cylinderRepository) applyFilters(query *gorm.DB, search, locationType, locationId string) *gorm.DB {
	if helper.HasSearch(search) {
		pattern := helper.SearchPattern(search)
		query = query.Joins("MasterItem").Where(
			"cylinder.barcode_sn LIKE ? OR cylinder.ownership_type LIKE ? OR cylinder.status LIKE ? OR cylinder.location_name LIKE ? OR master_item.name LIKE ? OR master_item.sku LIKE ? OR master_item.gas_type LIKE ?",
			pattern, pattern, pattern, pattern, pattern, pattern, pattern,
		)
	}
	if locationType != "" {
		query = query.Where("cylinder.location_type = ?", locationType)
	}
	if locationId != "" {
		query = query.Where("cylinder.location_id = ?", locationId)
	}
	return query
}

func (r *cylinderRepository) FindAll(page, limit int, search, locationType, locationId string) ([]model.Cylinder, int64, global.ErrorResponse) {
	var total int64
	if err := r.applyFilters(r.db.Model(&model.Cylinder{}), search, locationType, locationId).Count(&total).Error; err != nil {
		return nil, 0, global.InternalServerError(err)
	}

	var cylinders []model.Cylinder
	offset := (page - 1) * limit
	if err := r.applyFilters(r.db.Preload("MasterItem"), search, locationType, locationId).
		Order("cylinder.created_at desc").Offset(offset).Limit(limit).Find(&cylinders).Error; err != nil {
		return nil, 0, global.InternalServerError(err)
	}
	return cylinders, total, nil
}

func (r *cylinderRepository) FindByIdForUpdate(tx helper.Tx, id string) (*model.Cylinder, global.ErrorResponse) {
	var cylinder model.Cylinder
	if err := r.dbFromTx(tx).Where("id = ?", id).First(&cylinder).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, global.NotFoundError("Cylinder not found")
		}
		return nil, global.InternalServerError(err)
	}
	return &cylinder, nil
}

func (r *cylinderRepository) FindHydrotestDue(withinDays int) ([]model.Cylinder, global.ErrorResponse) {
	var cylinders []model.Cylinder
	now := time.Now()
	expiredBefore := now.AddDate(-constant.HydrotestValidityYears, 0, 0)
	dueSoonBy := now.AddDate(0, 0, withinDays)
	if err := r.db.Preload("MasterItem").
		Where("last_hydrotest_date < ? OR DATE_ADD(last_hydrotest_date, INTERVAL ? YEAR) <= ?",
			expiredBefore, constant.HydrotestValidityYears, dueSoonBy).
		Order("last_hydrotest_date asc").
		Find(&cylinders).Error; err != nil {
		return nil, global.InternalServerError(err)
	}
	return cylinders, nil
}

func (r *cylinderRepository) FindByVendorId(vendorId string) ([]model.Cylinder, global.ErrorResponse) {
	var cylinders []model.Cylinder
	err := r.db.Preload("MasterItem").
		Where("ownership_type = ? AND owner_id = ?", enum.OwnershipVendor, vendorId).
		Order("barcode_sn asc").
		Find(&cylinders).Error
	if err != nil {
		return nil, global.InternalServerError(err)
	}
	return cylinders, nil
}

func (r *cylinderRepository) CountByVendorIds(vendorIds []string) (map[string]int64, global.ErrorResponse) {
	counts := make(map[string]int64)
	if len(vendorIds) == 0 {
		return counts, nil
	}
	type row struct {
		OwnerId string
		Count   int64
	}
	var rows []row
	err := r.db.Model(&model.Cylinder{}).
		Select("owner_id, COUNT(*) as count").
		Where("ownership_type = ? AND owner_id IN ?", enum.OwnershipVendor, vendorIds).
		Group("owner_id").
		Scan(&rows).Error
	if err != nil {
		return nil, global.InternalServerError(err)
	}
	for _, row := range rows {
		counts[row.OwnerId] = row.Count
	}
	return counts, nil
}

func (r *cylinderRepository) CountByVendorId(vendorId string) (int64, global.ErrorResponse) {
	var count int64
	err := r.db.Model(&model.Cylinder{}).
		Where("ownership_type = ? AND owner_id = ?", enum.OwnershipVendor, vendorId).
		Count(&count).Error
	if err != nil {
		return 0, global.InternalServerError(err)
	}
	return count, nil
}

func (r *cylinderRepository) CountByItemId(itemId string) (int64, global.ErrorResponse) {
	var count int64
	err := r.db.Model(&model.Cylinder{}).Where("item_id = ?", itemId).Count(&count).Error
	if err != nil {
		return 0, global.InternalServerError(err)
	}
	return count, nil
}

func (r *cylinderRepository) CountByItemIds(itemIds []string) (map[string]map[enum.CylinderStatus]int64, global.ErrorResponse) {
	counts := make(map[string]map[enum.CylinderStatus]int64, len(itemIds))
	if len(itemIds) == 0 {
		return counts, nil
	}
	var rows []struct {
		ItemId string
		Status enum.CylinderStatus
		Total  int64
	}
	err := r.db.Model(&model.Cylinder{}).
		Select("item_id, status, COUNT(*) as total").
		Where("item_id IN ?", itemIds).
		Group("item_id, status").
		Scan(&rows).Error
	if err != nil {
		return nil, global.InternalServerError(err)
	}
	for _, row := range rows {
		if counts[row.ItemId] == nil {
			counts[row.ItemId] = map[enum.CylinderStatus]int64{}
		}
		counts[row.ItemId][row.Status] = row.Total
	}
	return counts, nil
}

func (r *cylinderRepository) FindOutstandingGroupedByCustomer() (map[string][]model.Cylinder, global.ErrorResponse) {
	var cylinders []model.Cylinder
	if err := r.db.Preload("MasterItem").Where("status = ?", enum.CylinderStatusOutstanding).
		Order("owner_id asc, barcode_sn asc").Find(&cylinders).Error; err != nil {
		return nil, global.InternalServerError(err)
	}
	grouped := make(map[string][]model.Cylinder)
	for _, cyl := range cylinders {
		key := ""
		if cyl.OwnerId != nil {
			key = *cyl.OwnerId
		}
		grouped[key] = append(grouped[key], cyl)
	}
	return grouped, nil
}

func (r *cylinderRepository) FindOutstanding() ([]model.Cylinder, global.ErrorResponse) {
	var cylinders []model.Cylinder
	if err := r.db.Preload("MasterItem").Where("status = ?", enum.CylinderStatusOutstanding).
		Order("barcode_sn asc").Find(&cylinders).Error; err != nil {
		return nil, global.InternalServerError(err)
	}
	return cylinders, nil
}

func (r *cylinderRepository) Update(tx helper.Tx, cylinder *model.Cylinder) global.ErrorResponse {
	if err := r.dbFromTx(tx).Save(cylinder).Error; err != nil {
		return global.InternalServerError(err)
	}
	return nil
}

func (r *cylinderRepository) FindById(id string) (*model.Cylinder, global.ErrorResponse) {
	var cylinder model.Cylinder
	err := r.db.Preload("MasterItem").Where("id = ?", id).First(&cylinder).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, global.NotFoundError("Cylinder not found")
		}
		return nil, global.InternalServerError(err)
	}
	return &cylinder, nil
}

func (r *cylinderRepository) FindByBarcode(barcode string) (*model.Cylinder, global.ErrorResponse) {
	var cylinder model.Cylinder
	err := r.db.Preload("MasterItem").Where("barcode_sn = ?", barcode).First(&cylinder).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, global.NotFoundError("Cylinder not found")
		}
		return nil, global.InternalServerError(err)
	}
	return &cylinder, nil
}

func (r *cylinderRepository) FindByBarcodes(tx helper.Tx, barcodes []string) ([]model.Cylinder, global.ErrorResponse) {
	if len(barcodes) == 0 {
		return nil, global.BadRequestError("barcodes are required")
	}

	unique := uniqueBarcodes(barcodes)
	var cylinders []model.Cylinder
	if err := r.dbFromTx(tx).Preload("MasterItem").Where("barcode_sn IN ?", unique).Find(&cylinders).Error; err != nil {
		return nil, global.InternalServerError(err)
	}

	if len(cylinders) != len(unique) {
		found := make(map[string]bool, len(cylinders))
		for _, c := range cylinders {
			found[c.BarcodeSN] = true
		}
		var missing []string
		for _, b := range unique {
			if !found[b] {
				missing = append(missing, b)
			}
		}
		return nil, global.BadRequestError(fmt.Sprintf("barcodes not found: %s", strings.Join(missing, ", ")))
	}

	return cylinders, nil
}

// UpdateStatusByIds moves every cylinder from one of `from` to `to` in one statement. `from`
// repeats the usecase guard inside the WHERE clause: if a row changed status after it was read,
// RowsAffected falls short and the caller rolls the whole transaction back.
func (r *cylinderRepository) UpdateStatusByIds(tx helper.Tx, ids []string, from []enum.CylinderStatus, to enum.CylinderStatus) global.ErrorResponse {
	if len(ids) == 0 {
		return nil
	}

	fromValues := make([]string, 0, len(from))
	seen := make(map[enum.CylinderStatus]struct{}, len(from))
	for _, status := range from {
		if _, ok := seen[status]; ok {
			continue
		}
		seen[status] = struct{}{}
		fromValues = append(fromValues, string(status))
	}

	query := r.dbFromTx(tx).Model(&model.Cylinder{}).Where("id IN ?", ids)
	if len(fromValues) > 0 {
		query = query.Where("status IN ?", fromValues)
	}

	result := query.Update("status", to)
	if result.Error != nil {
		return global.InternalServerError(result.Error)
	}
	if result.RowsAffected != int64(len(ids)) {
		return global.BadRequestError("cylinder status changed while processing, please retry")
	}
	return nil
}

func (r *cylinderRepository) UpdateLocationByIds(tx helper.Tx, ids []string, locationType enum.CylinderLocationType, locationId *string, locationName string) global.ErrorResponse {
	if len(ids) == 0 {
		return nil
	}
	if err := r.dbFromTx(tx).Model(&model.Cylinder{}).Where("id IN ?", ids).Updates(map[string]any{
		"location_type": locationType,
		"location_id":   locationId,
		"location_name": locationName,
	}).Error; err != nil {
		return global.InternalServerError(err)
	}
	return nil
}

// SetOutstandingSince starts the aging clock only when it is not running yet: DO issue sets it,
// and the later exchange-out must not reset it to the gate date.
func (r *cylinderRepository) SetOutstandingSince(tx helper.Tx, ids []string, since time.Time) global.ErrorResponse {
	if len(ids) == 0 {
		return nil
	}
	if err := r.dbFromTx(tx).Model(&model.Cylinder{}).
		Where("id IN ? AND outstanding_since IS NULL", ids).
		Update("outstanding_since", since).Error; err != nil {
		return global.InternalServerError(err)
	}
	return nil
}

func (r *cylinderRepository) ClearOutstandingSince(tx helper.Tx, ids []string) global.ErrorResponse {
	if len(ids) == 0 {
		return nil
	}
	if err := r.dbFromTx(tx).Model(&model.Cylinder{}).Where("id IN ?", ids).Update("outstanding_since", nil).Error; err != nil {
		return global.InternalServerError(err)
	}
	return nil
}

func (r *cylinderRepository) UpdateMaxDaysById(tx helper.Tx, id string, days int) global.ErrorResponse {
	if err := r.dbFromTx(tx).Model(&model.Cylinder{}).Where("id = ?", id).Update("max_days_at_customer", days).Error; err != nil {
		return global.InternalServerError(err)
	}
	return nil
}

func (r *cylinderRepository) UpdateMaxDaysByItemId(tx helper.Tx, itemId string, days int) (int64, global.ErrorResponse) {
	result := r.dbFromTx(tx).Model(&model.Cylinder{}).Where("item_id = ?", itemId).Update("max_days_at_customer", days)
	if result.Error != nil {
		return 0, global.InternalServerError(result.Error)
	}
	return result.RowsAffected, nil
}

func (r *cylinderRepository) Create(tx helper.Tx, cylinder *model.Cylinder) global.ErrorResponse {
	if err := r.dbFromTx(tx).Create(cylinder).Error; err != nil {
		return global.InternalServerError(err)
	}
	return nil
}

func (r *cylinderRepository) FindForLabels(ids []string, onlyUnlabeled bool, limit int) ([]model.Cylinder, global.ErrorResponse) {
	var cylinders []model.Cylinder
	query := r.db.Preload("MasterItem").Order("barcode_sn asc")
	if len(ids) > 0 {
		query = query.Where("id IN ?", ids)
	}
	if onlyUnlabeled {
		query = query.Where("label_printed_at IS NULL")
	}
	if limit > 0 {
		query = query.Limit(limit)
	}
	if err := query.Find(&cylinders).Error; err != nil {
		return nil, global.InternalServerError(err)
	}
	return cylinders, nil
}

func (r *cylinderRepository) MarkLabelPrinted(tx helper.Tx, ids []string, printedAt time.Time) global.ErrorResponse {
	if len(ids) == 0 {
		return nil
	}
	if err := r.dbFromTx(tx).Model(&model.Cylinder{}).Where("id IN ?", ids).Update("label_printed_at", printedAt).Error; err != nil {
		return global.InternalServerError(err)
	}
	return nil
}

func uniqueBarcodes(barcodes []string) []string {
	seen := make(map[string]bool)
	var unique []string
	for _, b := range barcodes {
		b = strings.TrimSpace(b)
		if b == "" || seen[b] {
			continue
		}
		seen[b] = true
		unique = append(unique, b)
	}
	return unique
}
