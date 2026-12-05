package service

// CustomerCacheCostDetail records the actual priced, disjoint token bucket.
// UnitPrice is per token before the customer multiplier, including resolved
// context/time/reasoning adjustments. It is display evidence only.
type CustomerCacheCostDetail struct {
	Kind      string  `json:"kind"`
	Tokens    int     `json:"tokens"`
	UnitPrice float64 `json:"unit_price"`
}
