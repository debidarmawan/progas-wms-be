package enum

import "testing"

func TestMasterItemKindIsValid(t *testing.T) {
	cases := []struct {
		name string
		kind MasterItemKind
		want bool
	}{
		{"cylinder", MasterItemKindCylinder, true},
		{"gas", MasterItemKindGas, true},
		{"spare part", MasterItemKindSparePart, true},
		{"empty", "", false},
		{"unknown", "bulk", false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.kind.IsValid(); got != c.want {
				t.Fatalf("IsValid() = %v, want %v", got, c.want)
			}
		})
	}
}

func TestMasterItemKindScanValue(t *testing.T) {
	var kind MasterItemKind
	if err := kind.Scan([]byte("gas")); err != nil {
		t.Fatalf("Scan() error = %v", err)
	}
	if kind != MasterItemKindGas {
		t.Fatalf("Scan() = %q, want %q", kind, MasterItemKindGas)
	}

	value, err := kind.Value()
	if err != nil {
		t.Fatalf("Value() error = %v", err)
	}
	if value != "gas" {
		t.Fatalf("Value() = %v, want %q", value, "gas")
	}
}
