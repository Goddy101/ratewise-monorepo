package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ClickPayload represents the data sent to the async worker
type ClickPayload struct {
	TrackingID         string
	DeviceHash         string // Now required for upsert
	SubAffiliateHandle string
	Vertical           string
	Provider           string
	IPAddress          string
	UserAgent          string
}

// Generate a deterministic hash based on immutable request headers
func generateDeviceHash(c *fiber.Ctx) string {
	ip := c.IP()
	ua := c.Get("User-Agent")
	lang := c.Get("Accept-Language")
	
	// Combine data
	rawString := fmt.Sprintf("%s|%s|%s", ip, ua, lang)
	
	// SHA-256 Hash
	hash := sha256.Sum256([]byte(rawString))
	return hex.EncodeToString(hash[:])
}

// SetupRoutes mounts the HTTP endpoints
func SetupRoutes(app *fiber.App, queue chan<- ClickPayload) {
	// In production, this map is loaded from Redis so you can change links without recompiling
	destinationMap := map[string]string{
		"sportybet": "https://www.sportybet.com/ng/?ref=ratewise&subid=",
		"fairmoney": "https://fairmoney.ng/apply?aff=",
	}

	app.Get("/go/:provider", func(c *fiber.Ctx) error {
		provider := c.Params("provider")
		subAffiliate := c.Query("sub", "default_ratewise")
		
		dest, exists := destinationMap[provider]
		if !exists {
			return c.Status(400).SendString("Invalid provider")
		}

		// 1. Generate tracking identifiers
		trackingID := uuid.New().String()
		deviceHash := generateDeviceHash(c)
		finalURL := dest + trackingID

		// 2. Push payload to Async Queue (Non-blocking)
		select {
		case queue <- ClickPayload{
			TrackingID:         trackingID,
			DeviceHash:         deviceHash, // Passed down correctly
			SubAffiliateHandle: subAffiliate,
			Vertical:           "sports", // Look this up from provider map later
			Provider:           provider,
			IPAddress:          c.IP(),
			UserAgent:          c.Get("User-Agent"),
		}:
			// Successfully queued
		default:
			// Queue is full (extreme spike) - log it, but redirect so we don't lose the conversion!
			log.Println("CRITICAL: Click queue full, dropping tracking write for TRK-ID:", trackingID)
		}

		// 3. Instant Redirect (Client experiences 0ms DB lag)
		return c.Redirect(finalURL, fiber.StatusFound)
	})
}

// ClickDBWorker listens to the channel and writes to Postgres in BATCHES
func ClickDBWorker(db *pgxpool.Pool, queue <-chan ClickPayload) {
	const batchSize = 100
	const flushInterval = 2 * time.Second

	batch := make([]ClickPayload, 0, batchSize)
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	for {
		select {
		case payload, ok := <-queue:
			if !ok {
				// Channel closed (graceful shutdown), flush remaining and exit
				if len(batch) > 0 {
					flushBatch(db, batch)
				}
				return
			}
			batch = append(batch, payload)
			if len(batch) >= batchSize {
				flushBatch(db, batch)
				batch = make([]ClickPayload, 0, batchSize) // Reset
			}

		case <-ticker.C:
			// Flush whatever is in the buffer every 2 seconds, even if not full
			if len(batch) > 0 {
				flushBatch(db, batch)
				batch = make([]ClickPayload, 0, batchSize) // Reset
			}
		}
	}
}

// flushBatch executes a single Postgres transaction for multiple clicks
func flushBatch(db *pgxpool.Pool, payloads []ClickPayload) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	b := &pgx.Batch{}

	for _, p := range payloads {
		// Use a CTE to chain the Upsert (User) and Insert (Click) in one atomic execution
		chainedQuery := `
			WITH upserted_user AS (
				INSERT INTO users (device_fingerprint, last_active_at)
				VALUES ($1, NOW())
				ON CONFLICT (device_fingerprint) DO UPDATE SET last_active_at = NOW()
				RETURNING id
			)
			INSERT INTO clicks (tracking_id, sub_affiliate_id, user_id, vertical, destination_provider, ip_hash, user_agent)
			SELECT 
				$2, 
				(SELECT id FROM sub_affiliates WHERE handle = $3), 
				id, 
				$4, $5, $6, $7
			FROM upserted_user;
		`
		b.Queue(chainedQuery, 
			p.DeviceHash,         // $1 (User Fingerprint)
			p.TrackingID,         // $2 (Click TRK-ID)
			p.SubAffiliateHandle, // $3 
			p.Vertical,           // $4
			p.Provider,           // $5
			p.IPAddress,          // $6
			p.UserAgent,          // $7
		)
	}

	// Execute the entire batch in one network round-trip to Postgres
	br := db.SendBatch(ctx, b)
	defer br.Close()

	// Verify all executions in the batch succeeded
	for i := 0; i < len(payloads); i++ {
		if _, err := br.Exec(); err != nil {
			log.Printf("Error processing batched click TRK-ID %s: %v\n", payloads[i].TrackingID, err)
		}
	}
}