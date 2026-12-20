package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"slices"
	"strconv"
	"time"
)

/*
   "id": 1,
   "customer": "alice",
   "amount": 120.5,
   "status": "paid",
   "created_at": "2026-12-01T10:00:00Z"
*/

type Order struct {
	ID        int       `json:"id"`
	Customer  string    `json:"customer"`
	Amount    float32   `json:"amount"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

var data []Order

func loadData() {
	f, err := os.ReadFile("./data.json")
	if err != nil {
		log.Fatalln(err)
	}
	log.Fatalln(json.Unmarshal(f, &data))

	slices.SortFunc(data, func(a, b Order) int {
		if a.ID < b.ID {
			return -1
		} else if a.ID > b.ID {
			return 1
		} else {
			return 0
		}
	})
}

func main() {
	loadData()

	mux := http.NewServeMux()

	// GET /orders/{id} returns 200, a 404 if the order doesn't exist, or a 400 if the id isn't a number.

	// POST /orders takes customer and amount. customer must not be empty and amount must be greater than 0. Reject unknown fields. The server assigns the id, sets status pending and fills in created_at. Return 201 with the new order.

	// PATCH /orders/{id}/status takes {"status":"paid"}. Only these changes are allowed: pending to paid, pending to cancelled, and paid to refunded. Any other change gets a 409.

	// GET /stats returns {"count":N,"revenue":X,"by_status":{...}}, where revenue is the sum of paid orders only.

	log.Fatalln(http.ListenAndServe("0.0.0.0:8080", mux))
}

// GET /orders returns orders sorted by id. It takes optional ?status= and ?customer= filters and ?limit=&offset= paging (default limit 10, max 100). A bad number gets a 400.
func getOrdersHandler(w http.ResponseWriter, r *http.Request) {
	setCommonHeaders(w)

	status := r.URL.Query().Get("status")
	customer := r.URL.Query().Get("customer")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")
	limit := 10
	offset := 0
	var err error

	if limitStr != "" {
		limit, err = strconv.Atoi(limitStr)
		if err != nil {
			sendErr(w, "Invalid 'limit' please use a valid integer!", http.StatusBadRequest)
			return
		}
		if limit < 0 {
			sendErr(w, "Invalid 'limit'. Value is too low!", http.StatusBadRequest)
			return
		}
		if limit > 100 {
			sendErr(w, "Invalid 'limit'. Value is too high!", http.StatusBadRequest)
			return
		}
	}

	if offsetStr != "" {
		offset, err = strconv.Atoi(offsetStr)
		if err != nil {
			sendErr(w, "Invalid 'offset'!", http.StatusBadRequest)
			return
		}
		if offset < 0 {
			sendErr(w, "Invalid 'offset'. Value is too low!", http.StatusBadRequest)
			return
		}
	}

	finalResult := []int{}

	if offset <= len(data)-1 {
		for i := offset; i < len(data) && i < offset+limit; i++ {
			v := data[i]

			if (status != "" && v.Status != status) ||
				(customer != "" && v.Customer != customer) {
				continue
			}

			finalResult = append(finalResult, v.ID)
		}
	}

	finalResp, err := json.Marshal(finalResult)
	if err != nil {
		sendErr(w, "Failed to return result JSON!", http.StatusBadRequest)
	}
	w.WriteHeader(http.StatusOK)
	if _, err = fmt.Fprint(w, string(finalResp)); err != nil {
		log.Fatalln(err)
	}
}

func getOrderByIdHandler(w http.ResponseWriter, r *http.Request) {
	setCommonHeaders(w)
}

func createOrderHandler(w http.ResponseWriter, r *http.Request) {
	setCommonHeaders(w)
}

func getOrderStatusByIdHandler(w http.ResponseWriter, r *http.Request) {
	setCommonHeaders(w)
}

type StatusResponse struct {
	Count   int     `json:"count"`
	Revenue float32 `json:"revenue"`
	// TODO: by_status
}

func getStatusHandler(w http.ResponseWriter, r *http.Request) {
	setCommonHeaders(w)
}

func patchOrderHandler(w http.ResponseWriter, r *http.Request) {
	setCommonHeaders(w)
}

func sendErr(w http.ResponseWriter, msg string, code int) {
	w.WriteHeader(code)
	if _, err := fmt.Fprintf(w, `{"error": %q}`, msg); err != nil {
		log.Fatalf("Failed to write JSON for: %q\nError: %v", msg, err)
	}
}

func setCommonHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
}
