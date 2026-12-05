package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SetupWebhookRoutes mounts the secure S2S endpoints
func SetupWebhookRoutes(app *fiber.App, db *pgxpool.Pool) {
	webhookGroup := app.Group("/webhook", S2SAuthMiddleware)

	webhookGroup.Post("/:provider", func(c *fiber.Ctx) error {
		provider := c.Params("provider")
		
		// 1. Safe JSON parsing using json.Number to prevent float64/int panics
		decoder := json.NewDecoder(c.Context().RequestBodyStream())
		decoder.UseNumber() 
		
		var rawPayload map[string]interface{}
		if err := decoder.Decode(&rawPayload); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON"})
		}

		// 2. Safe Extractor Function (Prevents runtime panics)
		trkID, txID, eventType, grossAmount, err := extractPayloadSafe(provider, rawPayload)
		if err != nil {
			log.Printf("Webhook malformed from %s: %v", provider, err)
			return c.Status(fiber.StatusBadRequest).SendString("Malformed payload")
		}

		// 3. Process the ledger update (Single Query)
		err = processConversionSingleQuery(db, provider, trkID, txID, eventType, grossAmount, rawPayload)
		if err != nil {
			log.Printf("Webhook processing failed for TX %s: %v", txID, err)
			// Return 500 so the provider knows to retry this webhook later
			return c.Status(fiber.StatusInternalServerError).SendString("Ledger update failed")
		}

		return c.SendStatus(fiber.StatusOK)
	})
}

// extractPayloadSafe safely checks types before assertion
func extractPayloadSafe(provider string, payload map[string]interface{}) (string, string, string, float64, error) {
	getString := func(key string) (string, error) {
		val, ok := payload[key].(string)
		if !ok {
			return "", fmt.Errorf("missing or invalid string for key: %s", key)
		}
		return val, nil
	}

	getFloat := func(key string) (float64, error) {
		val, ok := payload[key].(json.Number)
		if !ok {
			return 0, fmt.Errorf("missing or invalid number for key: %s", key)
		}
		return val.Float64()
	}

	switch provider {
	case "sportybet":
		trk, err1 := getString("subid")
		tx, err2 := getString("tx_ref")
		evt, err3 := getString("type")
		amt, err4 := getFloat("net_revenue")
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
			return "", "", "", 0, fmt.Errorf("sportybet payload missing required fields")
		}
		return trk, tx, evt, amt, nil
		
	case "fairmoney":
		trk, err1 := getString("aff_id")
		tx, err2 := getString("loan_id")
		evt, err3 := getString("status")
		amt, err4 := getFloat("loan_amount")
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
			return "", "", "", 0, fmt.Errorf("fairmoney payload missing required fields")
		}
		return trk, tx, evt, amt, nil
		
	default:
		return "", "", "", 0, fmt.Errorf("unknown provider: %s", provider)
	}
}

// processConversionSingleQuery executes the math and insert in one DB roundtrip
func processConversionSingleQuery(db *pgxpool.Pool, provider, trkID, txID, eventType string, grossAmount float64, rawPayload map[string]interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	payloadBytes, _ := json.Marshal(rawPayload)

	// Combine the lookup, the tier math, and the insert into a single atomic CTE
	// This reduces DB roundtrips from 2 to 1 and locks the data cleanly.
	query := `
		WITH click_data AS (
			SELECT c.tracking_id, s.revshare_tier, c.vertical
			FROM clicks c
			JOIN sub_affiliates s ON c.sub_affiliate_id = s.id
			WHERE c.tracking_id = $1
		),
		calculated_commissions AS (
			SELECT 
				tracking_id,
				CASE 
					WHEN vertical = 'sports' THEN ($4::numeric * 0.30)
					WHEN vertical = 'loans' THEN 4000.00
					ELSE 0
				END as ratewise_cut,
				CASE 
					WHEN vertical = 'sports' THEN ($4::numeric * 0.30) * revshare_tier
					WHEN vertical = 'loans' THEN 1000.00
					ELSE 0
				END as sub_affiliate_cut
			FROM click_data
		)
		INSERT INTO conversions (
			tracking_id, provider_transaction_id, event_type, 
			gross_amount_ngn, ratewise_commission_ngn, sub_affiliate_commission_ngn, 
			provider_payload, status, cleared_at
		)
		SELECT 
			tracking_id, $2, $3, $4, ratewise_cut, sub_affiliate_cut, $5, 'cleared', NOW()
		FROM calculated_commissions
		ON CONFLICT (provider_transaction_id) DO NOTHING;
	`

	_, err := db.Exec(ctx, query,
		trkID,
		txID,
		eventType,
		grossAmount,
		payloadBytes,
	)

	return err
}

// S2SAuthMiddleware ensures random bots cannot hit your webhook endpoints
func S2SAuthMiddleware(c *fiber.Ctx) error {
	token := c.Get("Authorization")
	if token != "Bearer YOUR_SECURE_S2S_TOKEN" {
		return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized S2S Call")
	}
	return c.Next()
}