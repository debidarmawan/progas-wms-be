package enum

import "database/sql/driver"

// MasterItemKind is the physical form of a master item: a serialized cylinder,
// loose (bulk) gas tracked by quantity, or a spare part.
type MasterItemKind string

const (
	MasterItemKindCylinder  MasterItemKind = "cylinder"
	MasterItemKindGas       MasterItemKind = "gas"
	MasterItemKindSparePart MasterItemKind = "spare_part"
)

func (k MasterItemKind) IsValid() bool {
	switch k {
	case MasterItemKindCylinder, MasterItemKindGas, MasterItemKindSparePart:
		return true
	default:
		return false
	}
}

func (k *MasterItemKind) Scan(value interface{}) error {
	var v string
	if err := scanString(&v, value); err != nil {
		return err
	}
	if v == "" {
		return nil
	}
	*k = MasterItemKind(v)
	return nil
}

func (k MasterItemKind) Value() (driver.Value, error) {
	return string(k), nil
}
