package helper

import (
	"progas-wms-be/enum"
	"testing"
)

func TestSummarizeCylinderStock(t *testing.T) {
	cases := []struct {
		name   string
		counts map[enum.CylinderStatus]int64
		want   CylinderStockBuckets
	}{
		{"empty input", nil, CylinderStockBuckets{}},
		{
			name: "each bucket",
			counts: map[enum.CylinderStatus]int64{
				enum.CylinderStatusReady:       3,
				enum.CylinderStatusEmpty:       2,
				enum.CylinderStatusInTransit:   1,
				enum.CylinderStatusOutstanding: 4,
				enum.CylinderStatusReadyToFill: 1,
				enum.CylinderStatusFilled:      2,
				enum.CylinderStatusMaintenance: 1,
			},
			want: CylinderStockBuckets{Ready: 3, Empty: 2, InField: 5, InProcess: 4, Total: 14},
		},
		{
			name: "lost and write off excluded from total",
			counts: map[enum.CylinderStatus]int64{
				enum.CylinderStatusEmpty:    2,
				enum.CylinderStatusLost:     5,
				enum.CylinderStatusWriteOff: 3,
			},
			want: CylinderStockBuckets{Empty: 2, Total: 2},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := SummarizeCylinderStock(c.counts); got != c.want {
				t.Errorf("SummarizeCylinderStock(%v) = %+v, want %+v", c.counts, got, c.want)
			}
		})
	}
}
