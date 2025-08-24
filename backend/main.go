package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"

	"copytrade_mexc/backend/internal/mexc"
	"copytrade_mexc/backend/internal/store"
	"copytrade_mexc/backend/internal/models"
)

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	port := getEnv("SERVER_PORT", "8080")
	mongoURI := getEnv("MONGODB_URI", "mongodb://localhost:27017")
	mongoDB := getEnv("MONGODB_DB", "copytrade_mvp")
	dryRunStr := getEnv("DRY_RUN", "true")
	dryRun := dryRunStr == "true" || dryRunStr == "1"

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	storeClient, err := store.NewMongoStore(ctx, mongoURI, mongoDB)
	if err != nil {
		log.Fatalf("failed to connect mongodb: %v", err)
	}
	defer storeClient.Close(context.Background())

	r := gin.Default()
	// enable basic CORS for local dev and simple deployments
	r.Use(cors.Default())

	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "time": time.Now().UTC()})
	})

	// create follower
	r.POST("/api/followers", func(c *gin.Context) {
		var req struct {
			Name      string  `json:"name" binding:"required"`
			ApiKey    string  `json:"apiKey" binding:"required"`
			ApiSecret string  `json:"apiSecret" binding:"required"`
			OpenType  int     `json:"openType"` // 1 isolated 2 cross
			Leverage  int     `json:"leverage"`
			Percent   float64 `json:"percent"` // default 0.2 means 20%
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if req.OpenType == 0 { req.OpenType = 1 }
		if req.Leverage == 0 { req.Leverage = 5 }
		if req.Percent == 0 { req.Percent = 0.2 }

		f := models.Follower{
			Name: req.Name,
			ApiKey: req.ApiKey,
			ApiSecret: req.ApiSecret,
			OpenType: req.OpenType,
			Leverage: req.Leverage,
			Percent: req.Percent,
			CreatedAt: time.Now(),
		}
		if err := storeClient.CreateFollower(c, &f); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"id": f.ID.Hex()})
	})

	// list followers
	r.GET("/api/followers", func(c *gin.Context) {
		followers, err := storeClient.ListFollowers(c)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		// mask api key
		res := make([]gin.H, 0, len(followers))
		for _, f := range followers {
			masked := ""
			if len(f.ApiKey) > 6 {
				masked = f.ApiKey[:3] + "***" + f.ApiKey[len(f.ApiKey)-3:]
			}
			res = append(res, gin.H{
				"id": f.ID.Hex(),
				"name": f.Name,
				"apiKey": masked,
				"openType": f.OpenType,
				"leverage": f.Leverage,
				"percent": f.Percent,
				"createdAt": f.CreatedAt,
			})
		}
		c.JSON(http.StatusOK, res)
	})

	// master order endpoint
	r.POST("/api/master/order", func(c *gin.Context) {
		var req struct {
			Symbol  string  `json:"symbol" binding:"required"`
			Side    string  `json:"side" binding:"required"` // OPEN_LONG, OPEN_SHORT, CLOSE_LONG, CLOSE_SHORT
			Percent float64 `json:"percent"`                  // e.g. 0.2 for 20%
			OrderType int   `json:"orderType"`               // 5 market, 6 market-to-current
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if req.Percent <= 0 { req.Percent = 0.2 }
		if req.OrderType == 0 { req.OrderType = 5 }

		followers, err := storeClient.ListFollowers(c)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// fetch reference price
		mx := mexc.NewClient("")
		price, err := mx.GetFairPrice(c, req.Symbol)
		if err != nil || price <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "failed to fetch price"})
			return
		}

		results := make([]gin.H, 0, len(followers))
		for _, f := range followers {
			assets, err := mx.GetAssets(c, f.ApiKey, f.ApiSecret)
			if err != nil {
				results = append(results, gin.H{"follower": f.Name, "error": err.Error()})
				continue
			}
			usdt := assets["USDT"]
			// calculate volume by quote, approximate to 4 decimals
			vol := (usdt.AvailableBalance * req.Percent * float64(f.Leverage)) / price
			if vol <= 0 {
				results = append(results, gin.H{"follower": f.Name, "skipped": "insufficient balance"})
				continue
			}
			// minimal vol
			if vol < 0.0001 { vol = 0.0001 }
			// round to 4 decimals
			volStr := strconv.FormatFloat(vol, 'f', 4, 64)
			volParsed, _ := strconv.ParseFloat(volStr, 64)

			if dryRun {
				results = append(results, gin.H{"follower": f.Name, "dryRun": true, "symbol": req.Symbol, "side": req.Side, "vol": volParsed, "orderType": req.OrderType})
				continue
			}

			// map side
			side := mexc.SideFromString(req.Side)
			orderReq := mexc.SubmitOrderRequest{
				Symbol: req.Symbol,
				Vol:    volParsed,
				Side:   side,
				Type:   req.OrderType,
				OpenType: f.OpenType,
				Leverage: f.Leverage,
			}
			resp, err := mx.SubmitOrder(c, f.ApiKey, f.ApiSecret, orderReq)
			if err != nil {
				results = append(results, gin.H{"follower": f.Name, "error": err.Error()})
				continue
			}
			results = append(results, gin.H{"follower": f.Name, "orderId": resp.OrderId})
		}

		c.JSON(http.StatusOK, gin.H{"price": price, "results": results})
	})

	log.Printf("server listening on :%s (dryRun=%v)", port, dryRun)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}