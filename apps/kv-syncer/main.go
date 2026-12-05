package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
)

type KVBulkPair struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func main() {
	log.Println("Starting RateWise KV Bulk Syncer (Hardened)...")

	redisUrl := os.Getenv("REDIS_URL")
	if redisUrl == "" {
		redisUrl = "redis://localhost:6379/0"
	}
	opt, _ := redis.ParseURL(redisUrl)
	rdb := redis.NewClient(opt)
	defer rdb.Close()

	accountID := os.Getenv("CF_ACCOUNT_ID")
	namespaceID := os.Getenv("CF_NAMESPACE_ID")
	apiToken := os.Getenv("CF_API_TOKEN")

	if accountID == "" || namespaceID == "" || apiToken == "" {
		log.Fatal("FATAL: Cloudflare API credentials are not set")
	}

	cfUrl := fmt.Sprintf("https://api.cloudflare.com/client/v4/accounts/%s/storage/kv/namespaces/%s/bulk", accountID, namespaceID)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Ensure graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// We sync every 15 seconds to respect Cloudflare rate limits
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-quit:
			log.Println("Shutting down KV Syncer...")
			return
		case <-ticker.C:
			processSyncCycle(ctx, rdb, cfUrl, apiToken)
		}
	}
}

func processSyncCycle(ctx context.Context, rdb *redis.Client, cfUrl, apiToken string) {
	// 1. Safe SCAN instead of dangerous KEYS *
	var allKeys []string
	var cursor uint64
	for {
		var keys []string
		var err error
		// Scan in batches of 500 to prevent Redis lockups
		keys, cursor, err = rdb.Scan(ctx, cursor, "odds:*", 500).Result()
		if err != nil {
			log.Printf("Redis SCAN Error: %v", err)
			return
		}
		allKeys = append(allKeys, keys...)
		if cursor == 0 {
			break
		}
	}

	if len(allKeys) == 0 {
		return
	}

	// 2. Redis Pipeline (MGET equivalent) to fetch all values in ONE network roundtrip
	cmds, err := rdb.Pipelined(ctx, func(pipe redis.Pipeliner) error {
		for _, key := range allKeys {
			pipe.Get(ctx, key)
		}
		return nil
	})
	if err != nil && err != redis.Nil {
		log.Printf("Redis Pipeline Error: %v", err)
		return
	}

	var allPairs []KVBulkPair
	for i, cmd := range cmds {
		val := cmd.(*redis.StringCmd).Val()
		if val != "" {
			allPairs = append(allPairs, KVBulkPair{Key: allKeys[i], Value: val})
		}
	}

	// 3. Chunking logic to respect Cloudflare's 10,000 pair limit per request
	chunkSize := 5000 
	for i := 0; i < len(allPairs); i += chunkSize {
		end := i + chunkSize
		if end > len(allPairs) {
			end = len(allPairs)
		}
		chunk := allPairs[i:end]

		err := pushToCloudflare(chunk, cfUrl, apiToken)
		if err != nil {
			log.Printf("Failed to push chunk %d-%d: %v", i, end, err)
		} else {
			log.Printf("Successfully synced %d odds to Cloudflare KV", len(chunk))
		}
	}
}

func pushToCloudflare(payload []KVBulkPair, cfUrl, apiToken string) error {
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("PUT", cfUrl, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+apiToken)
	req.Header.Set("Content-Type", "application/json")

	// Set a longer timeout for bulk uploads
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}
	return nil
}