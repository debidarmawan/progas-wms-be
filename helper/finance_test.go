package helper

import (
	"progas-wms-be/enum"
	"testing"
)

func TestCanAcceptPayment(t *testing.T) {
	cases := []struct {
		name    string
		paid    float64
		total   float64
		payment float64
		want    bool
	}{
		{"first full payment", 0, 100000, 100000, true},
		{"partial payment", 40000, 100000, 20000, true},
		{"exact remaining balance", 40000, 100000, 60000, true},
		{"overpay rejected", 90000, 100000, 20000, false},
		{"zero amount rejected", 0, 100000, 0, false},
		{"negative amount rejected", 0, 100000, -1, false},
		{"float noise still pays in full", 40000.004, 100000, 59999.996, true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := CanAcceptPayment(c.paid, c.total, c.payment); got != c.want {
				t.Errorf("CanAcceptPayment(%v, %v, %v) = %v, want %v", c.paid, c.total, c.payment, got, c.want)
			}
		})
	}
}
func TestDetermineInvoiceStatus(t *testing.T) {

	cases := []struct {
		name       string
		paidAmount float64
		total      float64
		want       enum.InvoiceStatus
	}{
		{"no payment yet", 0, 100000, enum.InvoiceStatusUnpaid},
		{"partial payment", 40000, 100000, enum.InvoiceStatusPartial},
		{"exact full payment", 100000, 100000, enum.InvoiceStatusPaid},
		{"overpayment still counts as paid", 100001, 100000, enum.InvoiceStatusPaid},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := DetermineInvoiceStatus(c.paidAmount, c.total)
			if got != c.want {
				t.Errorf("DetermineInvoiceStatus(%v, %v) = %v, want %v", c.paidAmount, c.total, got, c.want)
			}
		})
	}
}
