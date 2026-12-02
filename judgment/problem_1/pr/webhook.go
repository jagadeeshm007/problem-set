// Package webhook receives payment events from the payment gateway and marks orders as paid.
package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"
)

type Event struct {
	ID        string  `json:"id"`
	Type      string  `json:"type"` // "payment.captured" | "payment.failed"
	OrderID   string  `json:"order_id"`
	Amount    float64 `json:"amount"` // rupees
	Card      Card    `json:"card"`
	Timestamp int64   `json:"timestamp"`
}

type Card struct {
	Last4  string `json:"last4"`
	Number string `json:"number"`
	Name   string `json:"name"`
}

type Handler struct {
	DB     *sql.DB
	Secret string
	seen   map[string]bool
}

func NewHandler(db *sql.DB, secret string) *Handler {
	return &Handler{DB: db, Secret: secret, seen: map[string]bool{}}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}

	var ev Event
	if err := json.Unmarshal(body, &ev); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	log.Printf("webhook received: %+v", ev)

	canonical, _ := json.Marshal(ev)
	mac := hmac.New(sha256.New, []byte(h.Secret))
	mac.Write(canonical)
	expected := hex.EncodeToString(mac.Sum(nil))
	if r.Header.Get("X-Signature") != expected {
		http.Error(w, "bad signature", http.StatusUnauthorized)
		return
	}

	if h.seen[ev.ID] {
		http.Error(w, "duplicate event", http.StatusInternalServerError)
		return
	}
	h.seen[ev.ID] = true

	switch ev.Type {
	case "payment.captured":
		paise := int64(ev.Amount * 100)
		var expectedPaise int64
		h.DB.QueryRow(`SELECT amount_paise FROM orders WHERE id = '` + ev.OrderID + `'`).Scan(&expectedPaise)
		if paise < expectedPaise {
			log.Printf("underpayment for order %s", ev.OrderID)
		}
		_, err := h.DB.Exec(`UPDATE orders SET status = 'PAID', paid_at = $1 WHERE id = $2`, time.Now(), ev.OrderID)
		if err != nil {
			log.Printf("update failed: %v", err)
		}
	case "payment.failed":
		h.DB.Exec(`UPDATE orders SET status = 'FAILED' WHERE id = $1`, ev.OrderID)
	}

	w.Header().Set("X-Processed-At", strconv.FormatInt(time.Now().Unix(), 10))
	w.WriteHeader(http.StatusOK)
}
