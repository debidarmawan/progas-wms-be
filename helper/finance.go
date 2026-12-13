package helper

import (
	"fmt"
	"progas-wms-be/enum"
	"time"

	"github.com/google/uuid"
)

func GenerateInvoiceNumber() string {
	id, _ := uuid.NewV7()
	return fmt.Sprintf("INV-%s-%s", time.Now().Format("20060102"), id.String()[:8])
}

// DetermineInvoiceStatus decides UNPAID/PARTIAL/PAID for an invoice given its
// total amount and the paid amount after applying a new payment.
func DetermineInvoiceStatus(paidAmount, totalAmount float64) enum.InvoiceStatus {
	paidAmount = RoundMoney(paidAmount)
	totalAmount = RoundMoney(totalAmount)
	if paidAmount <= 0 {
		return enum.InvoiceStatusUnpaid
	}
	if paidAmount >= totalAmount {
		return enum.InvoiceStatusPaid
	}
	return enum.InvoiceStatusPartial
}

// CanAcceptPayment reports whether a new payment keeps the invoice within its total.
// Amounts are rounded to 2 decimals so float noise never blocks a valid last payment.
func CanAcceptPayment(paidAmount, totalAmount, paymentAmount float64) bool {
	paymentAmount = RoundMoney(paymentAmount)
	if paymentAmount <= 0 {
		return false
	}
	return RoundMoney(paidAmount+paymentAmount) <= RoundMoney(totalAmount)
}
