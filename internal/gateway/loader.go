package gateway

import (
	"gateway/internal/models"
	"gateway/internal/routes"
	"log"
	"sync"
	"time"
)

var (
	routeCache = make(map[string]*models.Route)
	mu         sync.RWMutex
)

func LoadRoutes() {
	routesList, err := routes.ListRoutes()
	if err != nil {
		log.Printf("Failed to load routes: %v", err)
		return
	}

	newCache := make(map[string]*models.Route)
	for i := range routesList {
		r := &routesList[i]
		if r.Enabled {
			key := r.Method + r.Path
			newCache[key] = r
			log.Printf("📝 Cached route: %s -> %s", key, r.UpstreamURL)
		}
	}

	mu.Lock()
	routeCache = newCache
	mu.Unlock()

	log.Printf("Loaded %d active routes", len(newCache))
}

func LoadGroups() ([]models.Group, error) {
	grouplist, err := routes.ListGroups()
	if err != nil {
		log.Printf("Failed to load groups: %v", err)
		return nil, err
	}

	return grouplist, nil
}

func GetRoute(method, path string) *models.Route {
	mu.RLock()
	defer mu.RUnlock()
	key := method + path

	return routeCache[key]
}

func StartRouteWatcher() {
	LoadRoutes()
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		for range ticker.C {
			LoadRoutes()
		}
	}()
}
