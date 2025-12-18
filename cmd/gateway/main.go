package main

import (
	"fmt"
	"gateway/internal/db"
	"gateway/internal/gateway"
	"gateway/internal/models"
	"gateway/internal/routes"
	"log"
	"slices"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

var (
	groupCache = []models.Group{}
	gmu        sync.RWMutex
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found or failed to load")
	}

	db.Init()
	r := gin.Default()
	routes.RegisterRoutes(r)

	go func() {
		ticker := time.NewTicker(5 * time.Second)
		for range ticker.C {
			groups, err := gateway.LoadGroups()
			if err != nil {
				log.Fatal(err.Error())
				return
			}
			for _, g := range groups {
				if !slices.Contains(groupCache, g) {
					name := r.Group("/" + g.Name)
					name.Any("/*path", gateway.ProxyHandler)

					gmu.Lock()
					groupCache = append(groupCache, g)
					gmu.Unlock()
				}
			}
		}
		fmt.Println(groupCache)
	}()

	gateway.StartRouteWatcher()
	r.Run(":8080")

	fmt.Printf("Running on port 8080")
}
