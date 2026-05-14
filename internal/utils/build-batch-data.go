package utils

import (
	"pricehub-api-gateway/internal/types"
	"strconv"
)

func BuildBatchData(items []types.Item) [][]string {
	data := [][]string{
		{"MPN", "Qty"},
	}

	for _, item := range items {
		qty := item.Quantity
		if qty == 0 {
			qty = 1
		}

		data = append(data, []string{
			item.MPN,
			strconv.Itoa(qty),
		})
	}

	return data
}
