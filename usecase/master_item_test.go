package usecase

import (
	"testing"

	"progas-wms-be/dto"
	"progas-wms-be/enum"
	"progas-wms-be/global"
	"progas-wms-be/helper"
	"progas-wms-be/model"
	"progas-wms-be/repository"
)

func TestOptionalId(t *testing.T) {
	const accountId = "account-id"
	cases := []struct {
		name string
		in   string
		want *string
	}{
		{"blank becomes nil", "", nil},
		{"keeps provided id", accountId, stringPtr(accountId)},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := optionalId(c.in)
			if c.want == nil {
				if got != nil {
					t.Fatalf("optionalId(%q) = %q, want nil", c.in, *got)
				}
				return
			}
			if got == nil || *got != *c.want {
				t.Fatalf("optionalId(%q) = %v, want %q", c.in, got, *c.want)
			}
		})
	}
}

// Regression: a blank COA mapping was saved as "" and violated fk_master_item_inventory_account.
func TestMasterItemUsecaseUpdateBlankAccountMappingStoresNull(t *testing.T) {
	item := &model.MasterItem{
		BaseModel:    model.BaseModel{Id: "item-id"},
		Name:         "Oxygen",
		SKU:          "GAS-O2",
		ItemType:     "gas",
		GasType:      "O2",
		IsSerialized: true,
	}
	repo := &fakeMasterItemRepo{byId: map[string]*model.MasterItem{"item-id": item}}
	usecase := NewMasterItemUsecase(fakeTxManager{}, repo, nil, nil, &fakeUomRepo{}, nil, fakeAuditLogRepo{})

	err := usecase.Update("actor-id", "item-id", &dto.UpdateMasterItemRequest{Name: "Oxygen", ItemType: "gas", GasType: "O2"})
	if err != nil {
		t.Fatalf("Update() error = %v, want nil", err.Error())
	}
	if repo.updated == nil {
		t.Fatal("Update() persisted no item")
	}
	if repo.updated.InventoryAccountId != nil {
		t.Fatalf("InventoryAccountId = %q, want nil (NULL)", *repo.updated.InventoryAccountId)
	}
	if repo.updated.RevenueAccountId != nil || repo.updated.CogsAccountId != nil {
		t.Fatalf("RevenueAccountId/CogsAccountId = %v/%v, want nil", repo.updated.RevenueAccountId, repo.updated.CogsAccountId)
	}
}

func stringPtr(value string) *string {
	return &value
}

// Regression: a blank uom_id was stored as "" and violated fk_master_item_uom,
// so leaving "Satuan (UOM)" empty surfaced a raw FK error instead of saving.
func TestMasterItemUsecaseBlankUomStoresNull(t *testing.T) {
	t.Run("create", func(t *testing.T) {
		repo := &fakeMasterItemRepo{}
		usecase := NewMasterItemUsecase(fakeTxManager{}, repo, nil, &fakeSparepartStockRepo{}, &fakeUomRepo{}, nil, fakeAuditLogRepo{})

		err := usecase.Create("actor-id", &dto.CreateMasterItemRequest{Name: "Regulator", SKU: "REG-1", ItemType: "gas", ItemKind: "spare_part"})
		if err != nil {
			t.Fatalf("Create() error = %v, want nil", err.Error())
		}
		if len(repo.created) != 1 {
			t.Fatalf("Create() persisted %d items, want 1", len(repo.created))
		}
		if repo.created[0].UomId != nil {
			t.Fatalf("UomId = %q, want nil (NULL)", *repo.created[0].UomId)
		}
	})

	t.Run("update", func(t *testing.T) {
		const uomId = "uom-id"
		item := &model.MasterItem{
			BaseModel: model.BaseModel{Id: "item-id"},
			Name:      "Regulator",
			SKU:       "REG-1",
			ItemType:  "gas",
			ItemKind:  enum.MasterItemKindSparePart,
			UomId:     stringPtr(uomId),
		}
		repo := &fakeMasterItemRepo{byId: map[string]*model.MasterItem{"item-id": item}}
		usecase := NewMasterItemUsecase(fakeTxManager{}, repo, nil, nil, &fakeUomRepo{}, nil, fakeAuditLogRepo{})

		err := usecase.Update("actor-id", "item-id", &dto.UpdateMasterItemRequest{Name: "Regulator", ItemType: "gas", ItemKind: "spare_part"})
		if err != nil {
			t.Fatalf("Update() error = %v, want nil", err.Error())
		}
		if repo.updated == nil || repo.updated.UomId != nil {
			t.Fatalf("UomId = %v, want nil (NULL)", repo.updated.UomId)
		}
	})
}

// fakeSparepartStockRepo records stock rows created for gas/spare-part items.
type fakeSparepartStockRepo struct {
	repository.SparepartStockRepository
	created []*model.SparepartStock
}

func (f *fakeSparepartStockRepo) Create(tx helper.Tx, stock *model.SparepartStock) global.ErrorResponse {
	f.created = append(f.created, stock)
	return nil
}

func (f *fakeSparepartStockRepo) FindByItemId(itemId string) (*model.SparepartStock, global.ErrorResponse) {
	for _, stock := range f.created {
		if stock.ItemId == itemId {
			return stock, nil
		}
	}
	return nil, global.NotFoundError("Sparepart stock not found")
}

// fakeCylinderCountRepo answers how many serialized units an item owns.
type fakeCylinderCountRepo struct {
	repository.CylinderRepository
	count int64
}

func (f *fakeCylinderCountRepo) CountByItemId(itemId string) (int64, global.ErrorResponse) {
	return f.count, nil
}

func TestResolveItemKind(t *testing.T) {
	cases := []struct {
		name       string
		kind       string
		serialized bool
		want       enum.MasterItemKind
		wantCode   int
	}{
		{"explicit gas", "gas", false, enum.MasterItemKindGas, 0},
		{"explicit kind wins over serialized flag", "spare_part", true, enum.MasterItemKindSparePart, 0},
		{"trims and lowercases", " Cylinder ", false, enum.MasterItemKindCylinder, 0},
		{"legacy serialized falls back to cylinder", "", true, enum.MasterItemKindCylinder, 0},
		{"legacy non-serialized falls back to spare part", "", false, enum.MasterItemKindSparePart, 0},
		{"unknown kind rejected", "bulk", false, "", 400},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := resolveItemKind(c.kind, c.serialized)
			if c.wantCode != 0 {
				if err == nil || err.GetCode() != c.wantCode {
					t.Fatalf("resolveItemKind(%q) error = %v, want status %d", c.kind, err, c.wantCode)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveItemKind(%q) error = %v, want nil", c.kind, err.Error())
			}
			if got != c.want {
				t.Fatalf("resolveItemKind(%q) = %q, want %q", c.kind, got, c.want)
			}
		})
	}
}

func TestMasterItemUsecaseCreateItemKind(t *testing.T) {
	cases := []struct {
		name           string
		req            dto.CreateMasterItemRequest
		wantCode       int
		wantKind       enum.MasterItemKind
		wantSerialized bool
		wantStockRows  int
	}{
		{
			name:          "gas kind allows gas_type without weights",
			req:           dto.CreateMasterItemRequest{Name: "Gas Argon", SKU: "GAS-ARGON", ItemType: "gas", ItemKind: "gas", GasType: "ARGON"},
			wantKind:      enum.MasterItemKindGas,
			wantStockRows: 1,
		},
		{
			name:           "legacy serialized request stays a cylinder",
			req:            dto.CreateMasterItemRequest{Name: "Oxygen", SKU: "GAS-O2", ItemType: "gas", IsSerialized: true, GasType: "O2"},
			wantKind:       enum.MasterItemKindCylinder,
			wantSerialized: true,
		},
		{
			name:     "spare part rejects gas_type",
			req:      dto.CreateMasterItemRequest{Name: "Regulator", SKU: "REG-1", ItemType: "gas", ItemKind: "spare_part", GasType: "O2"},
			wantCode: 400,
		},
		{
			name:     "cylinder requires gas_type",
			req:      dto.CreateMasterItemRequest{Name: "Oxygen", SKU: "GAS-O2", ItemType: "gas", ItemKind: "cylinder"},
			wantCode: 400,
		},
		{
			name:     "unknown kind rejected",
			req:      dto.CreateMasterItemRequest{Name: "Bulk", SKU: "BULK-1", ItemType: "gas", ItemKind: "bulk"},
			wantCode: 400,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := &fakeMasterItemRepo{}
			stockRepo := &fakeSparepartStockRepo{}
			usecase := NewMasterItemUsecase(fakeTxManager{}, repo, nil, stockRepo, &fakeUomRepo{}, nil, fakeAuditLogRepo{})

			err := usecase.Create("actor-id", &c.req)

			if c.wantCode != 0 {
				if err == nil || err.GetCode() != c.wantCode {
					t.Fatalf("Create() error = %v, want status %d", err, c.wantCode)
				}
				if len(repo.created) != 0 {
					t.Fatalf("Create() persisted %d items, want 0", len(repo.created))
				}
				return
			}
			if err != nil {
				t.Fatalf("Create() error = %v, want nil", err.Error())
			}
			if len(repo.created) != 1 {
				t.Fatalf("Create() persisted %d items, want 1", len(repo.created))
			}
			if got := repo.created[0].ItemKind; got != c.wantKind {
				t.Fatalf("ItemKind = %q, want %q", got, c.wantKind)
			}
			if got := repo.created[0].IsSerialized; got != c.wantSerialized {
				t.Fatalf("IsSerialized = %v, want %v", got, c.wantSerialized)
			}
			if len(stockRepo.created) != c.wantStockRows {
				t.Fatalf("stock rows created = %d, want %d", len(stockRepo.created), c.wantStockRows)
			}
		})
	}
}

func TestMasterItemUsecaseUpdateItemKind(t *testing.T) {
	cases := []struct {
		name      string
		item      model.MasterItem
		req       dto.UpdateMasterItemRequest
		cylinders int64
		wantCode  int
		wantKind  enum.MasterItemKind
		wantStock bool
	}{
		{
			name:     "spare part to gas allowed",
			item:     model.MasterItem{ItemKind: enum.MasterItemKindSparePart},
			req:      dto.UpdateMasterItemRequest{Name: "Gas Argon", ItemType: "gas", ItemKind: "gas", GasType: "ARGON"},
			wantKind: enum.MasterItemKindGas,
		},
		{
			name:     "gas to spare part allowed",
			item:     model.MasterItem{ItemKind: enum.MasterItemKindGas},
			req:      dto.UpdateMasterItemRequest{Name: "Regulator", ItemType: "gas", ItemKind: "spare_part"},
			wantKind: enum.MasterItemKindSparePart,
		},
		{
			name:     "cylinder to gas allowed while no unit registered",
			item:     model.MasterItem{ItemKind: enum.MasterItemKindCylinder, IsSerialized: true},
			req:      dto.UpdateMasterItemRequest{Name: "Gas Argon", ItemType: "gas", ItemKind: "gas", GasType: "ARGON"},
			wantKind: enum.MasterItemKindGas,
			// converted item must get a quantity stock row for the stock endpoints
			wantStock: true,
		},
		{
			name:      "cylinder to gas rejected while units registered",
			item:      model.MasterItem{ItemKind: enum.MasterItemKindCylinder, IsSerialized: true},
			req:       dto.UpdateMasterItemRequest{Name: "Gas Argon", ItemType: "gas", ItemKind: "gas", GasType: "ARGON"},
			cylinders: 2,
			wantCode:  400,
		},
		{
			name:      "cylinder to spare part rejected while units registered",
			item:      model.MasterItem{ItemKind: enum.MasterItemKindCylinder, IsSerialized: true},
			req:       dto.UpdateMasterItemRequest{Name: "Regulator", ItemType: "gas", ItemKind: "spare_part"},
			cylinders: 1,
			wantCode:  400,
		},
		{
			name:     "gas to cylinder rejected",
			item:     model.MasterItem{ItemKind: enum.MasterItemKindGas},
			req:      dto.UpdateMasterItemRequest{Name: "Oxygen", ItemType: "gas", ItemKind: "cylinder", GasType: "O2"},
			wantCode: 400,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			item := c.item
			item.BaseModel = model.BaseModel{Id: "item-id"}
			item.Name = "Regulator"
			item.SKU = "SKU-1"
			item.ItemType = "gas"
			repo := &fakeMasterItemRepo{byId: map[string]*model.MasterItem{"item-id": &item}}
			stockRepo := &fakeSparepartStockRepo{}
			usecase := NewMasterItemUsecase(fakeTxManager{}, repo, &fakeCylinderCountRepo{count: c.cylinders}, stockRepo, &fakeUomRepo{}, nil, fakeAuditLogRepo{})

			err := usecase.Update("actor-id", "item-id", &c.req)

			if c.wantCode != 0 {
				if err == nil || err.GetCode() != c.wantCode {
					t.Fatalf("Update() error = %v, want status %d", err, c.wantCode)
				}
				if repo.updated != nil {
					t.Fatal("Update() persisted a rejected item")
				}
				return
			}
			if err != nil {
				t.Fatalf("Update() error = %v, want nil", err.Error())
			}
			if repo.updated == nil {
				t.Fatal("Update() persisted no item")
			}
			if got := repo.updated.ItemKind; got != c.wantKind {
				t.Fatalf("ItemKind = %q, want %q", got, c.wantKind)
			}
			if got := len(stockRepo.created) > 0; got != c.wantStock {
				t.Fatalf("stock row created = %v, want %v", got, c.wantStock)
			}
		})
	}
}

// fakeCylinderSyncRepo records the bulk aging sync; the rest of the interface stays unused.
type fakeCylinderSyncRepo struct {
	repository.CylinderRepository
	syncedDays int
}

func (f *fakeCylinderSyncRepo) UpdateMaxDaysByItemId(tx helper.Tx, itemId string, days int) (int64, global.ErrorResponse) {
	f.syncedDays = days
	return 3, nil
}

func TestMasterItemUsecaseUpdateSyncsMaxDaysToCylinders(t *testing.T) {
	cases := []struct {
		name        string
		oldDays     int
		requestDays int
		wantSynced  int
	}{
		{"changed value syncs", 7, 30, 30},
		{"unchanged value skips", 30, 30, 0},
		{"zero does not wipe cylinders", 30, 0, 0},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			item := &model.MasterItem{
				BaseModel:         model.BaseModel{Id: "item-id"},
				Name:              "Oxygen",
				SKU:               "GAS-O2",
				ItemType:          "gas",
				GasType:           "O2",
				IsSerialized:      true,
				MaxDaysAtCustomer: c.oldDays,
			}
			repo := &fakeMasterItemRepo{byId: map[string]*model.MasterItem{"item-id": item}}
			cylinderRepo := &fakeCylinderSyncRepo{}
			usecase := NewMasterItemUsecase(fakeTxManager{}, repo, cylinderRepo, nil, &fakeUomRepo{}, nil, fakeAuditLogRepo{})

			req := &dto.UpdateMasterItemRequest{Name: "Oxygen", ItemType: "gas", GasType: "O2", MaxDaysAtCustomer: c.requestDays}
			if err := usecase.Update("actor-id", "item-id", req); err != nil {
				t.Fatalf("Update() error = %v, want nil", err.Error())
			}
			if cylinderRepo.syncedDays != c.wantSynced {
				t.Fatalf("synced days = %v, want %v", cylinderRepo.syncedDays, c.wantSynced)
			}
		})
	}
}
