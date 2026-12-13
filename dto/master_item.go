package dto

type CreateMasterItemRequest struct {
	Name              string  `json:"name" validate:"required"`
	SKU               string  `json:"sku" validate:"required"`
	ItemType          string  `json:"item_type" validate:"required"`
	ItemKind          string  `json:"item_kind"`
	GasType           string  `json:"gas_type"`
	HnaPrice          float64 `json:"hna_price" validate:"gte=0"`
	IsSerialized      bool    `json:"is_serialized"`
	EmptyWeightKg     float64 `json:"empty_weight_kg" validate:"gte=0"`
	GasWeightKg       float64 `json:"gas_weight_kg" validate:"gte=0"`
	MinStockAlert     int     `json:"min_stock_alert" validate:"gte=0"`
	MaxDaysAtCustomer int     `json:"max_days_at_customer" validate:"gte=0"`
	UomId             string  `json:"uom_id"`
	// Optional CoA mappings (see helper.ValidateItemAccountType for the allowed types).
	InventoryAccountId string `json:"inventory_account_id" validate:"omitempty,max=36"`
	RevenueAccountId   string `json:"revenue_account_id" validate:"omitempty,max=36"`
	CogsAccountId      string `json:"cogs_account_id" validate:"omitempty,max=36"`
}

type BulkCreateMasterItemRequest struct {
	Items []CreateMasterItemRequest `json:"items" validate:"required,min=1,dive"`
}

type UpdateMasterItemRequest struct {
	Name               string  `json:"name" validate:"required"`
	ItemType           string  `json:"item_type" validate:"required"`
	ItemKind           string  `json:"item_kind"`
	GasType            string  `json:"gas_type"`
	HnaPrice           float64 `json:"hna_price" validate:"gte=0"`
	EmptyWeightKg      float64 `json:"empty_weight_kg" validate:"gte=0"`
	GasWeightKg        float64 `json:"gas_weight_kg" validate:"gte=0"`
	MinStockAlert      int     `json:"min_stock_alert" validate:"gte=0"`
	MaxDaysAtCustomer  int     `json:"max_days_at_customer" validate:"gte=0"`
	UomId              string  `json:"uom_id"`
	InventoryAccountId string  `json:"inventory_account_id" validate:"omitempty,max=36"`
	RevenueAccountId   string  `json:"revenue_account_id" validate:"omitempty,max=36"`
	CogsAccountId      string  `json:"cogs_account_id" validate:"omitempty,max=36"`
}

type MasterItemResponse struct {
	Id                 string  `json:"id"`
	Name               string  `json:"name"`
	SKU                string  `json:"sku"`
	ItemType           string  `json:"item_type"`
	ItemKind           string  `json:"item_kind"`
	GasType            string  `json:"gas_type"`
	HnaPrice           float64 `json:"hna_price"`
	IsSerialized       bool    `json:"is_serialized"`
	EmptyWeightKg      float64 `json:"empty_weight_kg"`
	GasWeightKg        float64 `json:"gas_weight_kg"`
	MinStockAlert      int     `json:"min_stock_alert"`
	MaxDaysAtCustomer  int     `json:"max_days_at_customer"`
	UomId              string  `json:"uom_id,omitempty"`
	UomCode            string  `json:"uom_code,omitempty"`
	UomName            string  `json:"uom_name,omitempty"`
	StockQuantity      *int    `json:"stock_quantity,omitempty"`
	StockReady         int     `json:"stock_ready"`
	StockEmpty         int     `json:"stock_empty"`
	StockInField       int     `json:"stock_in_field"`
	StockInProcess     int     `json:"stock_in_process"`
	StockTotal         int     `json:"stock_total"`
	InventoryAccountId string  `json:"inventory_account_id,omitempty"`
	RevenueAccountId   string  `json:"revenue_account_id,omitempty"`
	CogsAccountId      string  `json:"cogs_account_id,omitempty"`
}
