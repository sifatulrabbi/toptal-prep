package main

import (
	"cmp"
	"encoding/json"
	"log"
	"os"
	"slices"
	"strings"
	"time"
)

var Data []Order

type Order struct {
	ID            string      `json:"id"`
	Status        string      `json:"status"`
	ShippingCents int         `json:"shipping_cents"`
	Coupon        *string     `json:"coupon"`
	Customer      Customer    `json:"customer"`
	Items         []OrderItem `json:"items"`
	CreatedAt     time.Time   `json:"created_at"`
}

type Customer struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Country string `json:"country"`
}

type OrderItem struct {
	SKU            string `json:"sku"`
	Name           string `json:"name"`
	Quantity       int    `json:"qty"`
	UnitPriceCents int    `json:"unit_price_cents"`
}

type Report struct {
	Summary        Summary          `json:"summary"`
	TopCustomers   []TopCustomer    `json:"top_customers"`
	MonthlyRevenue []MonthlyRevenue `json:"monthly_revenue"`
	TopSKUs        []TopSKU         `json:"top_skus"`
	RepeatBuyers   []RepeatBuyer    `json:"repeat_buyers"`
}

type Summary struct {
	Orders            int            `json:"orders"`
	DuplicatesRemoved int            `json:"duplicates_removed"`
	ByStatus          map[string]int `json:"by_status"`
}

type TopCustomer struct {
	CustomerID   string `json:"customer_id"`
	Name         string `json:"name"`
	Orders       int    `json:"orders"`
	RevenueCents int    `json:"revenue_cents"`
}

type MonthlyRevenue struct {
	Month        string `json:"month"`
	Orders       int    `json:"orders"`
	RevenueCents int    `json:"revenue_cents"`
}

type TopSKU struct {
	SKU          string `json:"sku"`
	Name         string `json:"name"`
	Units        int    `json:"units"`
	RevenueCents int    `json:"revenue_cents"`
}

type RepeatBuyer struct {
	CustomerID       string `json:"customer_id"`
	Name             string `json:"name"`
	CompletedOrders  int    `json:"completed_orders"`
	ShortestGapHours int    `json:"shortest_gap_hours"`
}

func main() {
	LoadData()

	data := Data[:0]
	seen := map[string]bool{}
	for _, o := range Data {
		id := strings.ToUpper(strings.TrimSpace(o.ID))
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = true
		data = append(data, o)
	}
	duplicates := len(Data) - len(data)
	Data = data

	slices.SortFunc(Data, func(a, b Order) int {
		return a.CreatedAt.Compare(b.CreatedAt)
	})

	var report Report

	report.Summary = Summary{
		Orders:            len(Data),
		DuplicatesRemoved: duplicates,
		ByStatus:          map[string]int{},
	}

	customerRevenueMap := map[string]*TopCustomer{}
	lastOrderByCustomer := map[string]*time.Time{}
	repeatBuyer := map[string]*RepeatBuyer{}
	ordersByMonth := map[string]*MonthlyRevenue{}
	topSKUs := map[string]*TopSKU{}

	for _, o := range Data {
		// order grouping by status
		status := strings.TrimSpace(strings.ToLower(o.Status))
		report.Summary.ByStatus[status]++
		o.Status = status

		if status != "completed" {
			continue
		}

		orderRevenue := 0

		// top SKUs
		for _, item := range o.Items {
			itemRevenue := (item.UnitPriceCents * item.Quantity)
			orderRevenue += itemRevenue

			item.SKU = strings.ToUpper(strings.TrimSpace(item.SKU))
			if _, ok := topSKUs[item.SKU]; !ok {
				topSKUs[item.SKU] = &TopSKU{item.SKU, item.Name, 0, 0}
			}
			topSKUs[item.SKU].Units += item.Quantity
			topSKUs[item.SKU].RevenueCents += itemRevenue
		}

		// top buyers and repeated buyers
		o.Customer.ID = strings.ToUpper(strings.TrimSpace(o.Customer.ID))

		if lastOrderDate, ok := lastOrderByCustomer[o.Customer.ID]; ok {
			var diff time.Duration
			if o.CreatedAt.Before(*lastOrderDate) {
				diff = lastOrderDate.Sub(o.CreatedAt)
			} else {
				diff = o.CreatedAt.Sub(*lastOrderDate)
			}
			diffInt := int(diff.Abs().Hours())
			if diffInt <= 168 {
				if _, ok := repeatBuyer[o.Customer.ID]; !ok {
					repeatBuyer[o.Customer.ID] = &RepeatBuyer{
						o.Customer.ID, o.Customer.Name, 0, diffInt,
					}
				}
				if repeatBuyer[o.Customer.ID].ShortestGapHours > diffInt {
					repeatBuyer[o.Customer.ID].ShortestGapHours = diffInt
				}
			}
		}
		lastOrderByCustomer[o.Customer.ID] = &o.CreatedAt

		if _, ok := customerRevenueMap[o.Customer.ID]; !ok {
			customerRevenueMap[o.Customer.ID] = &TopCustomer{o.Customer.ID, o.Customer.Name, 0, 0}
		}
		customerRevenueMap[o.Customer.ID].Orders++
		customerRevenueMap[o.Customer.ID].RevenueCents += orderRevenue

		// orders by month -- monthly revenue
		month := o.CreatedAt.UTC().Format("2006-01")
		if _, ok := ordersByMonth[month]; !ok {
			ordersByMonth[month] = &MonthlyRevenue{month, 0, 0}
		}
		ordersByMonth[month].RevenueCents += orderRevenue
		ordersByMonth[month].Orders++

	}

	for _, v := range repeatBuyer {
		c := customerRevenueMap[v.CustomerID]
		repeatBuyer[v.CustomerID].CompletedOrders = c.Orders
		report.RepeatBuyers = append(report.RepeatBuyers, *v)
	}
	slices.SortFunc(report.RepeatBuyers, func(a, b RepeatBuyer) int {
		return strings.Compare(a.CustomerID, b.CustomerID)
	})

	for _, v := range customerRevenueMap {
		report.TopCustomers = append(report.TopCustomers, *v)
	}
	slices.SortFunc(report.TopCustomers, func(a, b TopCustomer) int {
		c := cmp.Compare(b.RevenueCents, a.RevenueCents)
		if c == 0 {
			c = cmp.Compare(a.CustomerID, b.CustomerID)
		}
		return c
	})
	report.TopCustomers = report.TopCustomers[:min(len(report.TopCustomers), 10)]

	for _, v := range ordersByMonth {
		report.MonthlyRevenue = append(report.MonthlyRevenue, *v)
	}
	slices.SortFunc(report.MonthlyRevenue, func(a, b MonthlyRevenue) int {
		return strings.Compare(a.Month, b.Month)
	})

	for _, v := range topSKUs {
		report.TopSKUs = append(report.TopSKUs, *v)
	}
	slices.SortFunc(report.TopSKUs, func(a, b TopSKU) int {
		c := cmp.Compare(b.Units, a.Units)
		if c == 0 {
			c = cmp.Compare(a.SKU, b.SKU)
		}
		return c
	})
	report.TopSKUs = report.TopSKUs[:min(len(report.TopSKUs), 5)]

	// report export
	b, err := json.Marshal(report)
	checkAndFail(err, "Failed to marshal report data!")
	checkAndFail(os.WriteFile("./report.json", b, 0o644))
}

func LoadData() {
	f, err := os.ReadFile("p1-orders/orders.json")
	checkAndFail(err, "Failed to load the data file")
	checkAndFail(json.Unmarshal(f, &Data))
}

func checkAndFail(e error, messages ...string) {
	if e != nil {
		log.Fatalln(messages, e)
	}
}
