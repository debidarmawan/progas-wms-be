package config

import (
	"log"
	"progas-wms-be/enum"
	"progas-wms-be/model"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	err := db.AutoMigrate(
		&model.User{},
		&model.Role{},
		&model.RoleKey{},
		&model.RoleKeyMapping{},
		&model.AuditLog{},
		&model.Uom{},
		&model.MasterItem{},
		&model.CustomerItemPrice{},
		&model.Cylinder{},
		&model.CylinderLocation{},
		&model.Customer{},
		&model.CustomerSite{},
		&model.CustomerPO{},
		&model.CustomerPOLine{},
		&model.SalesOrder{},
		&model.SalesOrderLine{},
		&model.Vendor{},
		&model.SparepartStock{},
		&model.FillingBatch{},
		&model.FillingBatchDetail{},
		&model.FleetVehicle{},
		&model.Driver{},
		&model.DeliveryOrder{},
		&model.DeliveryOrderDetail{},
		&model.Invoice{},
		&model.Payment{},
		&model.Account{},
		&model.JournalEntry{},
		&model.JournalEntryLine{},
		&model.TermOfPayment{},
		&model.WorkOrder{},
		&model.WorkOrderSparepart{},
		&model.CylinderLedger{},
		&model.SparepartMovement{},
	)

	if err != nil {
		log.Fatal(err)
	}

	// Rows created before item_kind existed were filled with the 'cylinder' column
	// default; recover the real kind for the non-serialized ones.
	if err := db.Model(&model.MasterItem{}).
		Where("item_kind = ? AND is_serialized = ?", enum.MasterItemKindCylinder, false).
		Update("item_kind", enum.MasterItemKindSparePart).Error; err != nil {
		log.Fatal(err)
	}
}
