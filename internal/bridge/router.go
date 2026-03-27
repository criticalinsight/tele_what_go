package bridge

import (
	"math/rand"
	"tele_what_go/internal/config"
)

// Router handles the logic of selecting the appropriate route for a message.
// It is "Simple" because it is a value-based, side-effect-free selector.
type Router struct{}

// SelectRoute picks a route from a list based on weights.
func (r *Router) SelectRoute(routes []config.Route) config.Route {
	if len(routes) == 0 {
		return config.Route{}
	}
	if len(routes) == 1 {
		return routes[0]
	}

	totalWeight := 0
	for _, rt := range routes {
		if rt.Weight <= 0 {
			totalWeight += 1
		} else {
			totalWeight += rt.Weight
		}
	}

	pick := rand.Intn(totalWeight)
	currWeight := 0
	for _, route := range routes {
		w := route.Weight
		if w <= 0 {
			w = 1
		}
		currWeight += w
		if pick < currWeight {
			return route
		}
	}
	return routes[0]
}

// MatchRoutes filters a list of routes for a specific source ID.
func (r *Router) MatchRoutes(routes []config.Route, sourceType, sourceID string) []config.Route {
	var matched []config.Route
	for _, rt := range routes {
		if rt.SourceType == sourceType && rt.SourceID == sourceID {
			matched = append(matched, rt)
		}
	}
	return matched
}
