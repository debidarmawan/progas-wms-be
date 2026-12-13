package usecase

import (
	"fmt"
	"strings"

	"progas-wms-be/constant"
	"progas-wms-be/dto"
	"progas-wms-be/enum"
	"progas-wms-be/global"
	"progas-wms-be/helper"
	"progas-wms-be/mapper"
	"progas-wms-be/model"
	"progas-wms-be/repository"

	"github.com/gofiber/fiber/v3"
)

type MasterItemUsecase interface {
	FindAll(query *dto.ListQuery) (*dto.PaginatedResponse[dto.MasterItemResponse], global.ErrorResponse)
	FindById(id string) (*dto.MasterItemResponse, global.ErrorResponse)
	Create(actorUserId string, req *dto.CreateMasterItemRequest) global.ErrorResponse
	CreateBulk(actorUserId string, req *dto.BulkCreateMasterItemRequest) global.ErrorResponse
	Update(actorUserId, id string, req *dto.UpdateMasterItemRequest) global.ErrorResponse
}

type masterItemUsecase struct {
	txManager          helper.TxManager
	masterItemRepo     repository.MasterItemRepository
	cylinderRepo       repository.CylinderRepository
	sparepartStockRepo repository.SparepartStockRepository
	uomRepo            repository.UomRepository
	accountRepo        repository.AccountRepository
	auditLogRepo       repository.AuditLogRepository
}

func NewMasterItemUsecase(
	txManager helper.TxManager,
	masterItemRepo repository.MasterItemRepository,
	cylinderRepo repository.CylinderRepository,
	sparepartStockRepo repository.SparepartStockRepository,
	uomRepo repository.UomRepository,
	accountRepo repository.AccountRepository,
	auditLogRepo repository.AuditLogRepository,
) MasterItemUsecase {
	return &masterItemUsecase{
		txManager:          txManager,
		masterItemRepo:     masterItemRepo,
		cylinderRepo:       cylinderRepo,
		sparepartStockRepo: sparepartStockRepo,
		uomRepo:            uomRepo,
		accountRepo:        accountRepo,
		auditLogRepo:       auditLogRepo,
	}
}

func (u *masterItemUsecase) FindAll(query *dto.ListQuery) (*dto.PaginatedResponse[dto.MasterItemResponse], global.ErrorResponse) {
	page, limit, _ := helper.NormalizePagination(query)
	search := helper.NormalizeSearch(query.Search)
	sortBy := strings.ToLower(query.SortBy)
	if sortBy == "" {
		sortBy = "name"
	}
	if sortBy != "sku" && sortBy != "name" && sortBy != "hna_price" {
		return nil, global.BadRequestError("sort_by must be one of: sku, name, hna_price")
	}

	sortOrder := strings.ToLower(query.SortOrder)
	if sortOrder == "" {
		sortOrder = "asc"
	}
	if sortOrder != "asc" && sortOrder != "desc" {
		return nil, global.BadRequestError("sort_order must be one of: asc, desc")
	}

	itemType := strings.ToLower(strings.TrimSpace(query.ItemType))
	if itemType != "" && itemType != "gas" && itemType != "liquid" && itemType != "mix" {
		return nil, global.BadRequestError("item_type must be one of: gas, liquid, mix")
	}
	itemKind := strings.ToLower(strings.TrimSpace(query.ItemKind))
	if itemKind != "" && !enum.MasterItemKind(itemKind).IsValid() {
		return nil, global.BadRequestError("item_kind must be one of: cylinder, gas, spare_part")
	}

	items, total, err := u.masterItemRepo.FindAll(page, limit, search, sortBy, sortOrder, itemType, query.GasType, itemKind, query.IsSerialized)
	if err != nil {
		return nil, err
	}
	responses := mapper.ToMasterItemResponses(items)
	itemIds := make([]string, len(items))
	hasSerialized := false
	for i := range items {
		itemIds[i] = items[i].Id
		hasSerialized = hasSerialized || items[i].IsSerialized
	}

	var cylinderCounts map[string]map[enum.CylinderStatus]int64
	if hasSerialized {
		cylinderCounts, err = u.cylinderRepo.CountByItemIds(itemIds)
		if err != nil {
			return nil, err
		}
	}
	stockQuantities, stockErr := u.sparepartStockRepo.FindByItemIds(itemIds)
	if stockErr != nil {
		return nil, stockErr
	}

	for i := range responses {
		if items[i].IsSerialized {
			buckets := helper.SummarizeCylinderStock(cylinderCounts[items[i].Id])
			responses[i].StockReady = buckets.Ready
			responses[i].StockEmpty = buckets.Empty
			responses[i].StockInField = buckets.InField
			responses[i].StockInProcess = buckets.InProcess
			responses[i].StockTotal = buckets.Total
			continue
		}
		// Gas and spare part stock is a single sellable quantity.
		if qty, ok := stockQuantities[items[i].Id]; ok {
			qtyCopy := qty
			responses[i].StockQuantity = &qtyCopy
			responses[i].StockReady = qty
			responses[i].StockTotal = qty
		}
	}
	return &dto.PaginatedResponse[dto.MasterItemResponse]{
		Items: responses,
		Meta:  helper.BuildPaginationMeta(page, limit, total),
	}, nil
}

func (u *masterItemUsecase) FindById(id string) (*dto.MasterItemResponse, global.ErrorResponse) {
	item, err := u.masterItemRepo.FindById(id)
	if err != nil {
		return nil, err
	}
	var stockQty *int
	if !item.IsSerialized {
		stock, stockErr := u.sparepartStockRepo.FindByItemId(item.Id)
		if stockErr == nil {
			stockQty = &stock.Quantity
		}
	}
	return mapper.ToMasterItemResponse(item, stockQty), nil
}

func (u *masterItemUsecase) Create(actorUserId string, req *dto.CreateMasterItemRequest) global.ErrorResponse {
	if err := u.validateCreateRequest(req); err != nil {
		return err
	}

	tx := u.txManager.New()
	defer tx.CheckPanic()

	itemId, err := u.createMasterItemInTx(tx, req)
	if err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		tx.Rollback()
		return global.InternalServerError(err)
	}

	_ = u.auditLogRepo.Log(actorUserId, constant.AuditMasterItemCreate, constant.AuditObjectMasterItem, itemId, map[string]any{
		"sku":           req.SKU,
		"is_serialized": req.IsSerialized,
	})

	return nil
}

func (u *masterItemUsecase) CreateBulk(actorUserId string, req *dto.BulkCreateMasterItemRequest) global.ErrorResponse {
	seen := map[string]bool{}
	for _, item := range req.Items {
		if err := u.validateCreateRequest(&item); err != nil {
			return err
		}
		if seen[item.SKU] {
			return global.BadRequestError("duplicate SKU in request: " + item.SKU)
		}
		seen[item.SKU] = true
	}

	tx := u.txManager.New()
	defer tx.CheckPanic()

	createdIds := make([]string, 0, len(req.Items))
	for _, itemReq := range req.Items {
		itemId, err := u.createMasterItemInTx(tx, &itemReq)
		if err != nil {
			tx.Rollback()
			return err
		}
		createdIds = append(createdIds, itemId)
	}

	if err := tx.Commit(); err != nil {
		tx.Rollback()
		return global.InternalServerError(err)
	}

	for i, itemReq := range req.Items {
		_ = u.auditLogRepo.Log(actorUserId, constant.AuditMasterItemCreate, constant.AuditObjectMasterItem, createdIds[i], map[string]any{
			"sku":           itemReq.SKU,
			"is_serialized": itemReq.IsSerialized,
		})
	}

	return nil
}

func (u *masterItemUsecase) Update(actorUserId, id string, req *dto.UpdateMasterItemRequest) global.ErrorResponse {
	item, err := u.masterItemRepo.FindById(id)
	if err != nil {
		return err
	}

	wasSerialized := item.IsSerialized
	kind, kindErr := resolveItemKind(req.ItemKind, item.IsSerialized)
	if kindErr != nil {
		return kindErr
	}
	// Non-cylinder -> cylinder would leave quantity stock rows without a serialized unit,
	// so it stays unsupported. Cylinder -> quantity kind is fine while no unit exists yet.
	if kind == enum.MasterItemKindCylinder && !wasSerialized {
		return global.BadRequestError("item_kind cannot switch from non-cylinder to cylinder")
	}
	if kind != enum.MasterItemKindCylinder && wasSerialized {
		cylinders, countErr := u.cylinderRepo.CountByItemId(item.Id)
		if countErr != nil {
			return countErr
		}
		if cylinders > 0 {
			return global.BadRequestError(fmt.Sprintf("item still has %d registered cylinders; item_kind cannot be changed", cylinders))
		}
	}
	if kind == enum.MasterItemKindCylinder && req.GasType == "" {
		return global.BadRequestError("gas_type is required for serialized gas items")
	}
	if kind == enum.MasterItemKindSparePart && req.GasType != "" {
		return global.BadRequestError("gas_type is only applicable for cylinder or gas items")
	}

	item.Name = req.Name
	if !enum.MasterItemType(req.ItemType).IsValid() {
		return global.BadRequestError("item_type must be one of: gas, liquid, mix")
	}
	if _, err = u.resolveUomId(req.UomId); err != nil {
		return err
	}
	for _, mapping := range itemAccountMappings(req.InventoryAccountId, req.RevenueAccountId, req.CogsAccountId) {
		if err := u.validateAccountMapping(mapping.field, mapping.id); err != nil {
			return err
		}
	}
	item.UomId = optionalId(req.UomId)
	item.ItemType = req.ItemType
	item.ItemKind = kind
	item.IsSerialized = kind == enum.MasterItemKindCylinder
	item.GasType = req.GasType
	item.HnaPrice = req.HnaPrice
	item.EmptyWeightKg = req.EmptyWeightKg
	item.GasWeightKg = req.GasWeightKg
	item.MinStockAlert = req.MinStockAlert
	oldMaxDays := item.MaxDaysAtCustomer
	item.MaxDaysAtCustomer = req.MaxDaysAtCustomer
	item.InventoryAccountId = optionalId(req.InventoryAccountId)
	item.RevenueAccountId = optionalId(req.RevenueAccountId)
	item.CogsAccountId = optionalId(req.CogsAccountId)

	tx := u.txManager.New()
	defer tx.CheckPanic()

	if err = u.masterItemRepo.Update(tx, item); err != nil {
		tx.Rollback()
		return err
	}

	// A converted (former cylinder) item needs a quantity stock row for stock endpoints.
	if kind != enum.MasterItemKindCylinder && wasSerialized {
		if _, stockErr := u.sparepartStockRepo.FindByItemId(item.Id); stockErr != nil {
			if stockErr.GetCode() != fiber.StatusNotFound {
				tx.Rollback()
				return stockErr
			}
			if err := u.sparepartStockRepo.Create(tx, &model.SparepartStock{ItemId: item.Id}); err != nil {
				tx.Rollback()
				return err
			}
		}
	}

	synced := int64(0)
	// Only a changed, non-zero value is pushed to the cylinders: a blank master-item field
	// must not silently remove per-cylinder limits.
	if item.MaxDaysAtCustomer > 0 && item.MaxDaysAtCustomer != oldMaxDays {
		synced, err = u.cylinderRepo.UpdateMaxDaysByItemId(tx, item.Id, item.MaxDaysAtCustomer)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		tx.Rollback()
		return global.InternalServerError(err)
	}

	_ = u.auditLogRepo.Log(actorUserId, constant.AuditMasterItemUpdate, constant.AuditObjectMasterItem, item.Id, map[string]any{
		"sku":                       item.SKU,
		"max_days_synced_cylinders": synced,
	})

	return nil
}

func (u *masterItemUsecase) validateCreateRequest(req *dto.CreateMasterItemRequest) global.ErrorResponse {
	if !enum.MasterItemType(req.ItemType).IsValid() {
		return global.BadRequestError("item_type must be one of: gas, liquid, mix")
	}

	existing, err := u.masterItemRepo.FindBySKU(req.SKU)
	if err != nil && err.GetCode() != fiber.StatusNotFound {
		return err
	}
	if existing != nil {
		return global.BadRequestError("SKU already exists")
	}

	kind, kindErr := resolveItemKind(req.ItemKind, req.IsSerialized)
	if kindErr != nil {
		return kindErr
	}
	if kind == enum.MasterItemKindCylinder && req.GasType == "" {
		return global.BadRequestError("gas_type is required for serialized gas items")
	}
	if kind == enum.MasterItemKindSparePart && req.GasType != "" {
		return global.BadRequestError("gas_type is only applicable for cylinder or gas items")
	}
	if kind != enum.MasterItemKindCylinder && req.MaxDaysAtCustomer != 0 {
		return global.BadRequestError("max_days_at_customer is only applicable for serialized gas items")
	}
	if _, err := u.resolveUomId(req.UomId); err != nil {
		return err
	}
	for _, mapping := range itemAccountMappings(req.InventoryAccountId, req.RevenueAccountId, req.CogsAccountId) {
		if err := u.validateAccountMapping(mapping.field, mapping.id); err != nil {
			return err
		}
	}
	return nil
}

// itemAccountMappings pairs each CoA mapping slot with the requested account id.
func itemAccountMappings(inventoryAccountId, revenueAccountId, cogsAccountId string) []accountMapping {
	return []accountMapping{
		{constant.ItemAccountInventory, inventoryAccountId},
		{constant.ItemAccountRevenue, revenueAccountId},
		{constant.ItemAccountCogs, cogsAccountId},
	}
}

// resolveItemKind treats item_kind as the source of truth; legacy clients that only
// send is_serialized fall back to cylinder/spare_part.
func resolveItemKind(kind string, isSerialized bool) (enum.MasterItemKind, global.ErrorResponse) {
	resolved := enum.MasterItemKind(strings.ToLower(strings.TrimSpace(kind)))
	if resolved == "" {
		resolved = enum.MasterItemKindSparePart
		if isSerialized {
			resolved = enum.MasterItemKindCylinder
		}
	}
	if !resolved.IsValid() {
		return "", global.BadRequestError("item_kind must be one of: cylinder, gas, spare_part")
	}
	return resolved, nil
}

// optionalId maps a blank id to nil so optional FK columns are stored as NULL (an
// empty string fails the foreign key constraint).
func optionalId(id string) *string {
	if id == "" {
		return nil
	}
	return &id
}

// accountMapping is one CoA mapping slot on a master item.
type accountMapping struct {
	field string
	id    string
}

// validateAccountMapping guards one optional CoA mapping slot.
func (u *masterItemUsecase) validateAccountMapping(field, accountId string) global.ErrorResponse {
	if accountId == "" {
		return nil
	}
	account, err := u.accountRepo.FindById(accountId)
	if err != nil {
		if err.GetCode() == fiber.StatusNotFound {
			return global.BadRequestError(field + " not found")
		}
		return err
	}
	if !account.IsActive {
		return global.BadRequestError(field + " must reference an active account")
	}
	if mapErr := helper.ValidateItemAccountType(field, account.Type); mapErr != nil {
		return global.BadRequestError(mapErr.Error())
	}
	return nil
}

// resolveUomId validates an optional uom_id reference against the UOM table.
func (u *masterItemUsecase) resolveUomId(uomId string) (string, global.ErrorResponse) {
	if uomId == "" {
		return "", nil
	}
	if _, err := u.uomRepo.FindById(uomId); err != nil {
		if err.GetCode() == fiber.StatusNotFound {
			return "", global.BadRequestError("uom not found")
		}
		return "", err
	}
	return uomId, nil
}

func (u *masterItemUsecase) createMasterItemInTx(tx helper.Tx, req *dto.CreateMasterItemRequest) (string, global.ErrorResponse) {
	kind, _ := resolveItemKind(req.ItemKind, req.IsSerialized) // validated in validateCreateRequest
	item := &model.MasterItem{
		Name:               req.Name,
		SKU:                req.SKU,
		ItemType:           req.ItemType,
		ItemKind:           kind,
		GasType:            req.GasType,
		HnaPrice:           req.HnaPrice,
		IsSerialized:       kind == enum.MasterItemKindCylinder,
		EmptyWeightKg:      req.EmptyWeightKg,
		GasWeightKg:        req.GasWeightKg,
		MinStockAlert:      req.MinStockAlert,
		MaxDaysAtCustomer:  req.MaxDaysAtCustomer,
		UomId:              optionalId(req.UomId),
		InventoryAccountId: optionalId(req.InventoryAccountId),
		RevenueAccountId:   optionalId(req.RevenueAccountId),
		CogsAccountId:      optionalId(req.CogsAccountId),
	}

	if err := u.masterItemRepo.Create(tx, item); err != nil {
		return "", err
	}

	if kind != enum.MasterItemKindCylinder {
		stock := &model.SparepartStock{ItemId: item.Id, Quantity: 0}
		if err := u.sparepartStockRepo.Create(tx, stock); err != nil {
			return "", err
		}
	}

	return item.Id, nil
}
