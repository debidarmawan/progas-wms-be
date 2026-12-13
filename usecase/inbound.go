package usecase

import (
	"fmt"
	"progas-wms-be/constant"
	"progas-wms-be/dto"
	"progas-wms-be/enum"
	"progas-wms-be/global"
	"progas-wms-be/helper"
	"progas-wms-be/model"
	"progas-wms-be/repository"
	"strings"
)

type InboundUsecase interface {
	EmptyReceive(actorUserId string, req *dto.BarcodeListRequest) (*dto.BarcodeOperationResponse, global.ErrorResponse)
	PreFillQC(actorUserId string, req *dto.BarcodeListRequest) (*dto.BarcodeOperationResponse, global.ErrorResponse)
	PostFillQC(actorUserId string, req *dto.BarcodeListRequest) (*dto.BarcodeOperationResponse, global.ErrorResponse)
}

type inboundUsecase struct {
	txManager    helper.TxManager
	cylinderRepo repository.CylinderRepository
	ledgerRepo   repository.CylinderLedgerRepository
	auditLogRepo repository.AuditLogRepository
}

func NewInboundUsecase(
	txManager helper.TxManager,
	cylinderRepo repository.CylinderRepository,
	ledgerRepo repository.CylinderLedgerRepository,
	auditLogRepo repository.AuditLogRepository,
) InboundUsecase {
	return &inboundUsecase{
		txManager:    txManager,
		cylinderRepo: cylinderRepo,
		ledgerRepo:   ledgerRepo,
		auditLogRepo: auditLogRepo,
	}
}

func (u *inboundUsecase) EmptyReceive(actorUserId string, req *dto.BarcodeListRequest) (*dto.BarcodeOperationResponse, global.ErrorResponse) {
	if err := helper.ValidateBarcodeList(req.Barcodes); err != nil {
		return nil, global.BadRequestError(err.Error())
	}

	tx := u.txManager.New()
	defer tx.CheckPanic()

	cylinders, err := u.cylinderRepo.FindByBarcodes(tx, req.Barcodes)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	var invalid []string
	var ids []string
	var processed []string
	var toUpdate []model.Cylinder
	for _, cyl := range cylinders {
		if !helper.CanReceiveAsEmpty(cyl.Status) {
			invalid = append(invalid, fmt.Sprintf("%s (%s)", cyl.BarcodeSN, cyl.Status))
			continue
		}
		ids = append(ids, cyl.Id)
		processed = append(processed, cyl.BarcodeSN)
		toUpdate = append(toUpdate, cyl)
	}

	if len(invalid) > 0 {
		tx.Rollback()
		return nil, global.BadRequestError(fmt.Sprintf("invalid cylinder status for empty receive: %s", strings.Join(invalid, ", ")))
	}

	repository.LogCylinderStatusChanges(u.ledgerRepo, tx, toUpdate, enum.CylinderStatusEmpty, constant.LedgerActionEmptyReceive, constant.AuditObjectCylinder, "")
	if err := u.cylinderRepo.UpdateStatusByIds(tx, ids, helper.CylinderStatuses(toUpdate), enum.CylinderStatusEmpty); err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := u.cylinderRepo.ClearOutstandingSince(tx, ids); err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := u.cylinderRepo.UpdateLocationByIds(tx, ids, enum.CylinderLocationWarehouse, nil, ""); err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		tx.Rollback()
		return nil, global.InternalServerError(err)
	}

	_ = u.auditLogRepo.Log(actorUserId, constant.AuditEmptyReceive, constant.AuditObjectCylinder, "", map[string]any{
		"barcodes": processed,
		"count":    len(processed),
	})

	return &dto.BarcodeOperationResponse{
		ProcessedCount: len(processed),
		Barcodes:       processed,
	}, nil
}

func (u *inboundUsecase) PreFillQC(actorUserId string, req *dto.BarcodeListRequest) (*dto.BarcodeOperationResponse, global.ErrorResponse) {
	if err := helper.ValidateBarcodeList(req.Barcodes); err != nil {
		return nil, global.BadRequestError(err.Error())
	}

	tx := u.txManager.New()
	defer tx.CheckPanic()

	cylinders, err := u.cylinderRepo.FindByBarcodes(tx, req.Barcodes)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	var invalid []string
	var ids []string
	var processed []string
	var toUpdate []model.Cylinder
	for _, cyl := range cylinders {
		if !helper.CanPreFillQC(cyl.Status) {
			invalid = append(invalid, fmt.Sprintf("%s (%s)", cyl.BarcodeSN, cyl.Status))
			continue
		}
		ids = append(ids, cyl.Id)
		processed = append(processed, cyl.BarcodeSN)
		toUpdate = append(toUpdate, cyl)
	}

	if len(invalid) > 0 {
		tx.Rollback()
		return nil, global.BadRequestError(fmt.Sprintf("invalid cylinder status for pre-fill QC: %s", strings.Join(invalid, ", ")))
	}

	repository.LogCylinderStatusChanges(u.ledgerRepo, tx, toUpdate, enum.CylinderStatusReadyToFill, constant.LedgerActionPreFillQC, constant.AuditObjectCylinder, "")
	if err := u.cylinderRepo.UpdateStatusByIds(tx, ids, helper.CylinderStatuses(toUpdate), enum.CylinderStatusReadyToFill); err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := u.cylinderRepo.UpdateLocationByIds(tx, ids, enum.CylinderLocationWarehouse, nil, ""); err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		tx.Rollback()
		return nil, global.InternalServerError(err)
	}

	_ = u.auditLogRepo.Log(actorUserId, constant.AuditPreFillQC, constant.AuditObjectCylinder, "", map[string]any{
		"barcodes": processed,
		"count":    len(processed),
	})

	return &dto.BarcodeOperationResponse{
		ProcessedCount: len(processed),
		Barcodes:       processed,
	}, nil
}

func (u *inboundUsecase) PostFillQC(actorUserId string, req *dto.BarcodeListRequest) (*dto.BarcodeOperationResponse, global.ErrorResponse) {
	if err := helper.ValidateBarcodeList(req.Barcodes); err != nil {
		return nil, global.BadRequestError(err.Error())
	}

	tx := u.txManager.New()
	defer tx.CheckPanic()

	cylinders, err := u.cylinderRepo.FindByBarcodes(tx, req.Barcodes)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	var invalid []string
	var ids []string
	var processed []string
	var toUpdate []model.Cylinder
	for _, cyl := range cylinders {
		if !helper.CanPostFillQC(cyl.Status) {
			invalid = append(invalid, fmt.Sprintf("%s (%s)", cyl.BarcodeSN, cyl.Status))
			continue
		}
		ids = append(ids, cyl.Id)
		processed = append(processed, cyl.BarcodeSN)
		toUpdate = append(toUpdate, cyl)
	}

	if len(invalid) > 0 {
		tx.Rollback()
		return nil, global.BadRequestError(fmt.Sprintf("invalid cylinder status for post-fill QC: %s", strings.Join(invalid, ", ")))
	}

	repository.LogCylinderStatusChanges(u.ledgerRepo, tx, toUpdate, enum.CylinderStatusReady, constant.LedgerActionPostFillQC, constant.AuditObjectCylinder, "")
	if err := u.cylinderRepo.UpdateStatusByIds(tx, ids, helper.CylinderStatuses(toUpdate), enum.CylinderStatusReady); err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := u.cylinderRepo.UpdateLocationByIds(tx, ids, enum.CylinderLocationWarehouse, nil, ""); err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		tx.Rollback()
		return nil, global.InternalServerError(err)
	}

	_ = u.auditLogRepo.Log(actorUserId, constant.AuditPostFillQC, constant.AuditObjectCylinder, "", map[string]any{
		"barcodes": processed,
		"count":    len(processed),
	})

	return &dto.BarcodeOperationResponse{
		ProcessedCount: len(processed),
		Barcodes:       processed,
	}, nil
}
