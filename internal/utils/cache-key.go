package utils

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"pricehub-api-gateway/internal/types"
)

func BuildCacheKey(items []types.Item) []string {
	hashes := []string{}

	for _, item := range items {
		b, _ := json.Marshal(item.MPN)

		hash := sha1.Sum(b)

		hashes = append(hashes, hex.EncodeToString(hash[:]))
	}

	return hashes
}
