package helper

import "progas-wms-be/enum"

// CylinderStockBuckets groups an item's serialized units for list views.
type CylinderStockBuckets struct {
	Ready     int
	Empty     int
	InField   int
	InProcess int
	Total     int
}

// SummarizeCylinderStock maps raw status counts into the list buckets. LOST and WRITE_OFF
// units are not stock anymore, so they stay out of Total.
func SummarizeCylinderStock(counts map[enum.CylinderStatus]int64) CylinderStockBuckets {
	var buckets CylinderStockBuckets
	for status, count := range counts {
		qty := int(count)
		switch status {
		case enum.CylinderStatusReady:
			buckets.Ready += qty
		case enum.CylinderStatusEmpty:
			buckets.Empty += qty
		case enum.CylinderStatusInTransit, enum.CylinderStatusOutstanding:
			buckets.InField += qty
		case enum.CylinderStatusReadyToFill, enum.CylinderStatusFilled, enum.CylinderStatusMaintenance:
			buckets.InProcess += qty
		}
	}
	buckets.Total = buckets.Ready + buckets.Empty + buckets.InField + buckets.InProcess
	return buckets
}
