package storage

import (
	_ "embed"
	"encoding/json"
)

// One owned catalogue supplies both native validation and the embedded UI.
//
//go:embed market-catalog.json
var marketCatalogueJSON []byte

type expandedMarketRule struct {
	Key     string   `json:"key"`
	Mode    string   `json:"mode"`
	Choices []string `json:"choices"`
}
type expandedSportMarkets struct {
	Match  []expandedMarketRule `json:"match"`
	Player []expandedMarketRule `json:"player"`
}

var expandedCatalogue = func() map[string]expandedSportMarkets {
	var d map[string]expandedSportMarkets
	if err := json.Unmarshal(marketCatalogueJSON, &d); err != nil {
		panic("Invalid embedded market catalogue: " + err.Error())
	}
	return d
}()

func extendedMarket(sport, key string) (expandedMarketRule, bool) {
	if sport == "NBA" {
		sport = "Basketball"
	}
	s, ok := expandedCatalogue[sport]
	if !ok {
		return expandedMarketRule{}, false
	}
	for _, r := range append(append([]expandedMarketRule{}, s.Match...), s.Player...) {
		if r.Key == key {
			return r, true
		}
	}
	return expandedMarketRule{}, false
}

func hasExtendedMarkets(sport string) bool {
	if sport == "NBA" {
		sport = "Basketball"
	}
	_, ok := expandedCatalogue[sport]
	return ok
}
