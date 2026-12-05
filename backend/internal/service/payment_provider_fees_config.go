package service

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// NullableFeeRateField preserves PATCH's absent / null / numeric distinction.
type NullableFeeRateField struct {
	Set   bool
	Value *float64
}

func (f *NullableFeeRateField) UnmarshalJSON(data []byte) error {
	f.Set = true
	f.Value = nil
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var value float64
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	f.Value = &value
	return nil
}

// MethodFeeRatesPatch replaces the whole override map. Use {} to clear it;
// null (including a null entry) is rejected rather than interpreted as zero.
type MethodFeeRatesPatch map[string]float64

func (f *MethodFeeRatesPatch) UnmarshalJSON(data []byte) error {
	var values map[string]*float64
	if err := json.Unmarshal(data, &values); err != nil {
		return err
	}
	if values == nil {
		return fmt.Errorf("method_fee_rates must be an object; use {} to clear overrides")
	}
	next := make(MethodFeeRatesPatch, len(values))
	for method, value := range values {
		if value == nil {
			return fmt.Errorf("method_fee_rates.%s must be a number; omit the key to inherit", method)
		}
		next[method] = *value
	}
	*f = next
	return nil
}
