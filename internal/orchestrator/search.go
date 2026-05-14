package orchestrator

import (
	"context"
	"fmt"
	"pricehub-api-gateway/internal/cache"
	"pricehub-api-gateway/internal/client"
	"pricehub-api-gateway/internal/logger"
	"pricehub-api-gateway/internal/model"
	"pricehub-api-gateway/internal/types"
	"pricehub-api-gateway/internal/utils"

	"go.uber.org/zap"
)

type SearchOrchestrator struct {
	db    *client.DBClient
	cache cache.Cache
}

func NewSearchOrchestrator(db *client.DBClient, cache cache.Cache) *SearchOrchestrator {
	return &SearchOrchestrator{
		db:    db,
		cache: cache,
	}
}

func (o *SearchOrchestrator) Search(ctx context.Context, items []types.Item) ([]model.Offer, []types.Item, bool) {
	logger.L.Info("Orchestrator search started",
		zap.Any("item_count", len(items)),
	)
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
			logger.L.Info("Items found in cash",
				zap.Any("row", found),
			)
			result = append(result, cached...)
		} else {
			missedItems = append(missedItems, items[i])
			logger.L.Info("Items not found in cash",
				zap.Any("row", missedItems),
			)
		}
	}

	if len(missedItems) == 0 {
		return result, nil, false
	}

	logger.L.Info("Calling db service",
		zap.Any("items row", missedItems),
		zap.Any("items count", len(missedItems)),
	)

	dbRes, dbErr := o.db.Search(ctx, missedItems)
	if dbErr != nil {
		partial = true
		logger.L.Error("Failed getting response from pricelist`s database",
			zap.Error(dbErr),
		)
	} else {
		result = append(result, dbRes...)
	}

	logger.L.Info("Response from database-pricelists service",
		zap.Any("response db row", dbRes),
		zap.Any("response db count", len(dbRes)),
	)

	return result, missedItems, partial
}
