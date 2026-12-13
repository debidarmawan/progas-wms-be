package usecase

import (
	"progas-wms-be/constant"
	"progas-wms-be/dto"
	"progas-wms-be/enum"
	"progas-wms-be/global"
	"progas-wms-be/helper"
	"progas-wms-be/mapper"
	"progas-wms-be/model"
	"progas-wms-be/repository"
	"time"
)

type PaymentUsecase interface {
	Record(actorUserId, invoiceId string, req *dto.RecordPaymentRequest) (*dto.InvoiceResponse, global.ErrorResponse)
}

type paymentUsecase struct {
	txManager    helper.TxManager
	paymentRepo  repository.PaymentRepository
	invoiceRepo  repository.InvoiceRepository
	customerRepo repository.CustomerRepository
	auditLogRepo repository.AuditLogRepository
}

func NewPaymentUsecase(
	txManager helper.TxManager,
	paymentRepo repository.PaymentRepository,
	invoiceRepo repository.InvoiceRepository,
	customerRepo repository.CustomerRepository,
	auditLogRepo repository.AuditLogRepository,
) PaymentUsecase {
	return &paymentUsecase{
		txManager:    txManager,
		paymentRepo:  paymentRepo,
		invoiceRepo:  invoiceRepo,
		customerRepo: customerRepo,
		auditLogRepo: auditLogRepo,
	}
}

func (u *paymentUsecase) Record(actorUserId, invoiceId string, req *dto.RecordPaymentRequest) (*dto.InvoiceResponse, global.ErrorResponse) {
	amount := helper.RoundMoney(req.Amount)

	tx := u.txManager.New()
	defer tx.CheckPanic()

	// [BUGFIX] lock the invoice row before reading the balance: two payments landing together
	// must not both pass the overpay check against the same stale paid_amount.
	invoice, err := u.invoiceRepo.FindByIdForUpdate(tx, invoiceId)
	if err != nil {
		tx.Rollback()
		return nil, err
	}
	if invoice.Status == enum.InvoiceStatusPaid || invoice.Status == enum.InvoiceStatusCancelled {
		tx.Rollback()
		return nil, global.BadRequestError("invoice is already paid or cancelled")
	}
	if !helper.CanAcceptPayment(invoice.PaidAmount, invoice.TotalAmount, amount) {
		tx.Rollback()
		return nil, global.BadRequestError("payment amount exceeds remaining invoice balance")
	}

	newPaidAmount := helper.RoundMoney(invoice.PaidAmount + amount)
	status := helper.DetermineInvoiceStatus(newPaidAmount, invoice.TotalAmount)

	payment := &model.Payment{
		BaseModel:   model.BaseModel{CreatedBy: actorUserId},
		InvoiceId:   invoice.Id,
		Amount:      amount,
		PaidAt:      time.Now(),
		Method:      req.Method,
		ReferenceNo: req.ReferenceNo,
	}
	if err := u.paymentRepo.Create(tx, payment); err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := u.invoiceRepo.AdjustPaidAmount(tx, invoice.Id, amount, string(status)); err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := u.customerRepo.AdjustOutstandingBalance(tx, invoice.CustomerId, -amount); err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		tx.Rollback()
		return nil, global.InternalServerError(err)
	}

	_ = u.auditLogRepo.Log(actorUserId, constant.AuditPaymentRecord, constant.AuditObjectPayment, payment.Id, map[string]any{
		"invoice_id": invoice.Id,
		"amount":     amount,
	})

	updated, err := u.invoiceRepo.FindById(invoice.Id)
	if err != nil {
		return nil, err
	}
	return mapper.ToInvoiceResponse(updated, true), nil
}
