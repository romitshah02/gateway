package gateway

import (
	"log"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

func ProxyHandler(c *gin.Context) {
	method := c.Request.Method
	path := c.Request.URL.Path

	log.Printf("🔍 Original path: %s", path)

	if _, after, ok := strings.Cut(path[1:], "/"); ok {
		path = "/" + after
	}

	route := GetRoute(method, path)
	if route == nil {
		c.JSON(404, gin.H{"error": "No route found"})
		return
	}

	targetURL, err := url.Parse(route.UpstreamURL)
	if err != nil {
		log.Printf("Invalid URL: %v", err)
		c.JSON(500, gin.H{"error": "Invalid upstream URL"})
		return
	}

	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	// CRITICAL: Modify request for proxy
	c.Request.URL.Host = targetURL.Host
	c.Request.URL.Scheme = targetURL.Scheme
	c.Request.Host = targetURL.Host

	proxy.ServeHTTP(c.Writer, c.Request)
	log.Printf("Proxy completed")
}
