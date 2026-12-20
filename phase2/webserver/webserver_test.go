package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestWebServer(t *testing.T) {
	loadData()

	t.Run("GET /orders?customer=alice returns ids 1 and 3", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/orders?customer=alice", nil)
		rec := httptest.NewRecorder()

		getOrdersHandler(rec, req)

		var resp []int
		t.Fatalf("Invalid JSON: %v", json.NewDecoder(rec.Body).Decode(&resp))
		if !slices.Equal(resp, []int{1, 3}) {
			t.Fatalf("got: %v | want: 1, 3\n", resp)
		}
	})

	t.Run("GET /orders?limit=2&offset=3 returns id 4 only", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/orders?limit=2&offset=3", nil)
		rec := httptest.NewRecorder()

		getOrdersHandler(rec, req)

		var resp []int
		t.Fatalf("Invalid JSON: %v\n", json.NewDecoder(rec.Body).Decode(&resp))
		if !slices.Equal(resp, []int{4}) {
			t.Fatalf("got: %v | want: 4\n", resp)
		}
	})

	t.Run("GET /stats returns count 4 and revenue 420.5", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/stats", nil)
		rec := httptest.NewRecorder()

		getStatusHandler(rec, req)

		if rec.Result().StatusCode != http.StatusOK {
			t.Fatalf("Invalid response status code. Want: %d | got: %d\n",
				rec.Result().StatusCode, http.StatusOK)
		}

		var resp StatusResponse
		t.Fatalf("Invalid JSON: %v\n", json.NewDecoder(rec.Body).Decode(&resp))

		want := StatusResponse{Count: 4, Revenue: float32(420.5)}
		if want != resp {
			t.Fatalf("got: %v | want: %v\n", resp, want)
		}
	})

	t.Run(`PATCH /orders/3/status with {"status":"paid"} returns 409`, func(t *testing.T) {
		bodyJson, _ := json.Marshal(`{"status":"paid"}`)
		req := httptest.NewRequest(http.MethodPatch, "/orders/3/status", bytes.NewBuffer(bodyJson))
		rec := httptest.NewRecorder()

		patchOrderHandler(rec, req)

		if rec.Result().StatusCode != http.StatusConflict {
			t.Fatalf("Invalid response status code. Want: %d | got: %d\n",
				rec.Result().StatusCode, http.StatusConflict)
		}
	})

	t.Run(`POST /orders with {"customer":"dan","amount":-5} returns 400`, func(t *testing.T) {
		body, _ := json.Marshal(`{"customer":"dan","amount":-5}`)
		req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewBuffer(body))
		rec := httptest.NewRecorder()

		createOrderHandler(rec, req)

		if rec.Result().StatusCode != http.StatusBadRequest {
			t.Fatalf("Invalid response status code. Want: %d | got: %d\n",
				rec.Result().StatusCode, http.StatusBadRequest)
		}
	})

	t.Run(`POST /orders with {"customer":"dan","amount":10,"x":1} returns 400`, func(t *testing.T) {
		body, _ := json.Marshal(`"customer":"dan","amount":10,"x":1`)
		req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewBuffer(body))
		rec := httptest.NewRecorder()

		createOrderHandler(rec, req)

		if rec.Result().StatusCode != http.StatusBadRequest {
			t.Fatalf("Invalid response status code. Want: %d | got: %d\n",
				rec.Result().StatusCode, http.StatusBadRequest)
		}
	})
}
