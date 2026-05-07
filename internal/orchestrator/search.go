package orchestrator

import (
	"api-gateway/internal/cache"
	"api-gateway/internal/client"
	"api-gateway/internal/config"
	"api-gateway/internal/model"
	"api-gateway/internal/types"
	"api-gateway/internal/utils"
	"context"
	"fmt"
	"time"
)

type SearchOrchestrator struct {
	dynamic *client.DynamicClient
	db      *client.DBClient
	cache   cache.Cache
}

func NewSearchOrchestrator(cfg config.Config) *SearchOrchestrator {
	return &SearchOrchestrator{
		dynamic: client.NewDynamicClient(cfg),
		db:      client.NewDBClient(cfg),
		cache:   cache.NewRedisCache(cfg),
	}
}

func (o *SearchOrchestrator) Search(ctx context.Context, items []types.Item) ([]model.Offer, bool) {
	keys := utils.BuildCacheKey(items)
	fmt.Println(keys)

	var (
		result      []model.Offer
		missedItems []types.Item
		partial     bool
	)

	for i, key := range keys {
		var cached []model.Offer

		found, err := o.cache.Get(key, &cached)
		if err == nil && found && len(cached) > 0 {
			result = append(result, cached...)
		} else {
			missedItems = append(missedItems, items[i])
		}
	}

	if len(missedItems) == 0 {
		return result, false
	}

	dbRes, dbErr := o.db.Search(ctx, missedItems)
	if dbErr != nil {
		partial = true
	} else {
		result = append(result, dbRes...)
	}

	go func(items []types.Item) {
		ctxDyn, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		dynamicRes, err := o.dynamic.Search(ctxDyn, items)
		if err != nil {
			return
		}

		grouped := make(map[string][]model.Offer)

		for _, offer := range dynamicRes {
			grouped[offer.RequestedMPN] = append(grouped[offer.RequestedMPN], offer)
		}

		for _, item := range items {
			key := utils.BuildCacheKey([]types.Item{item})[0]

			if offers, ok := grouped[item.MPN]; ok {
				_ = o.cache.Set(key, offers, 10*time.Minute)
			}
		}
	}(missedItems)

	return result, partial
}
