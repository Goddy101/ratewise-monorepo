package infrastructure

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PaystackTransferRequest struct {
	Source    string `json:"source"`
	Amount    int64  `json:"amount"` 
	Recipient string `json:"recipient"`
	Reason    string `json:"reason"`
	Reference string `json:"reference"` // <-- CRITICAL: Idempotency Key
}

func ExecuteWeeklyPayouts(db *pgxpool.Pool) {
	// ... (Step 1 eligibleQuery logic remains exactly the same) ...
}

func processPayeeTransaction(db *pgxpool.Pool, subAffiliateID, recipientCode string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	tx, err := db.Begin(ctx)
	if err != nil {
		log.Printf("Failed to begin TX for %s: %v", subAffiliateID, err)
		return
	}
	// Note: We use a custom defer here so we only rollback if we haven't committed
	committed := false
	defer func() {
		if !committed {
			tx.Rollback(context.Background()) 
		}
	}()

	lockQuery := `
		SELECT c.id, c.sub_affiliate_commission_ngn 
		FROM conversions c
		JOIN clicks cl ON c.tracking_id = cl.tracking_id
		WHERE cl.sub_affiliate_id = $1 AND c.status = 'cleared' AND c.payout_id IS NULL
		FOR UPDATE SKIP LOCKED
	`
	lockedRows, err := tx.Query(ctx, lockQuery, subAffiliateID)
	// ... (Error handling and row scanning remains the same) ...

	if len(conversionIDs) == 0 {
		return 
	}

	// 2. Generate a unique Reference ID for Idempotency
	idempotencyRef := uuid.New().String()

	// 3. Create the Payout Ledger Record using our specific reference
	var payoutID string
	insertPayout := `
		INSERT INTO payouts (id, sub_affiliate_id, amount_ngn, status, paystack_transfer_code) 
		VALUES ($1, $2, $3, 'processing', $1) RETURNING id
	`
	// We temporarily store the idempotencyRef in paystack_transfer_code so we can track it
	err = tx.QueryRow(ctx, insertPayout, idempotencyRef, subAffiliateID, totalPayout).Scan(&payoutID)
	// ... (Error handling) ...

	// 4. Bind the Conversions to the new Payout ID
	updateConversions := `UPDATE conversions SET payout_id = $1 WHERE id = ANY($2)`
	_, err = tx.Exec(ctx, updateConversions, payoutID, conversionIDs)
	// ... (Error handling) ...

	// CRITICAL SHIFT: We MUST commit the database transaction BEFORE hitting Paystack.
	// If we commit after, and the DB crashes during the commit, Paystack sent the money but we lost the record.
	if err = tx.Commit(ctx); err != nil {
		log.Printf("CRITICAL: Failed to commit prep for payout %s to DB: %v", payoutID, err)
		return
	}
	committed = true // Prevent the defer from rolling back

	// 5. Hit the Paystack API with the Idempotency Key
	paystackRef, apiErr := triggerPaystackTransfer(recipientCode, totalPayout, idempotencyRef)
	
	// 6. Update the record based on API response outside the original transaction
	updateStatus := `UPDATE payouts SET status = $1, paystack_transfer_code = $2 WHERE id = $3`
	if apiErr != nil {
		// Log a critical alert. A human must investigate if Paystack failed AFTER we marked it processing.
		log.Printf("CRITICAL ALERT: Paystack API Failed/Timeout for Ref %s: %v. Manual check required.", idempotencyRef, apiErr)
		_, _ = db.Exec(context.Background(), updateStatus, "failed", idempotencyRef, payoutID)
		return 
	}

	// Success
	_, _ = db.Exec(context.Background(), updateStatus, "success", paystackRef, payoutID)
}

func triggerPaystackTransfer(recipientCode string, amountNGN float64, reference string) (string, error) {
	apiKey := os.Getenv("PAYSTACK_SECRET_KEY")
	
	payload := PaystackTransferRequest{
		Source:    "balance",
		Amount:    int64(amountNGN * 100),
		Recipient: recipientCode,
		Reason:    "RateWise Weekly Affiliate Commission",
		Reference: reference, // Pass the idempotency key
	}

	jsonData, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", "https://api.paystack.co/transfer", bytes.NewBuffer(jsonData))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	// ... (The rest of the HTTP execution remains the same) ...
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode >= 400 {
		return "", fmt.Errorf("paystack transfer request failed: %v", err)
	}
	defer resp.Body.Close()

	// Parse the response to get the transfer code
	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	
	data, ok := result["data"].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("unexpected paystack response format")
	}

	transferCode, _ := data["transfer_code"].(string)
	return transferCode, nil
}