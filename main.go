package main

import (
	"embed"
	"fmt"
	"html/template"
	"log"
	"math/rand"
	"net/http"
	"os"
	"runtime"
	"time"
)

var startTime = time.Now()

//go:embed templates/*
var templatesFS embed.FS

type Product struct {
	ID         string
	Name       string
	Price      string
	Category   string
	Tag        string
	ImageColor string
	WaitTime   string
}

type PageData struct {
	Hostname   string
	NodeName   string
	PodIP      string
	GoVersion  string
	OSArch     string
	Uptime     string
	UserAgent  string

	HeroTitle string
	HeroDesc  string

	Products  []Product
	CartCount int
	Time      ServerTime
}

type ServerTime struct {
	Formatted string
}

func randomHexColor() string {
	colors := []string{
		"#12c2e9", "#c471ed", "#f64f59", // Gradient 1: Blue to Pink
		"#00b09b", "#96c93d", // Gradient 2: Emerald
		"#fc4a1a", "#f7b733", // Gradient 3: Sunset
		"#8E2DE2", "#4A00E0", // Gradient 4: Cosmic purple
		"#ff00cc", "#333399", // Gradient 5: Synthwave
		"#FF416C", "#FF4B2B", // Gradient 6: Blood moon
		"#00B4DB", "#0083B0", // Gradient 7: Deep sea
	}
	return colors[rand.Intn(len(colors))]
}

func generateMockProducts() []Product {
	products := []Product{
		{ID: "PROD-KA8", Name: "K8s Cluster Core", Price: "$244.99", Category: "Infrastructure", Tag: "Bestseller", ImageColor: randomHexColor(), WaitTime: "In Stock"},
		{ID: "PROD-YB4", Name: "YAML Linting Service", Price: "$14.50", Category: "Software", Tag: "", ImageColor: randomHexColor(), WaitTime: "Instant License"},
		{ID: "PROD-HLM", Name: "Helm Chart Template Pro", Price: "$19.00", Category: "Software", Tag: "New", ImageColor: randomHexColor(), WaitTime: "In Stock"},
		{ID: "PROD-POD", Name: "Pod Replica Manager", Price: "$29.99", Category: "Controls", Tag: "Hot", ImageColor: randomHexColor(), WaitTime: "Low Stock"},
		{ID: "PROD-ING", Name: "Ingress Router VIP", Price: "$89.99", Category: "Network", Tag: "Sale", ImageColor: randomHexColor(), WaitTime: "In Stock"},
		{ID: "PROD-SEC", Name: "Secret Vault Node", Price: "$149.00", Category: "Hardware", Tag: "", ImageColor: randomHexColor(), WaitTime: "Backordered"},
		{ID: "PROD-MTR", Name: "Prometheus Metrics Module", Price: "$45.00", Category: "Monitoring", Tag: "Pro", ImageColor: randomHexColor(), WaitTime: "In Stock"},
		{ID: "PROD-GRF", Name: "Grafana Dashboards Plus", Price: "$59.99", Category: "Monitoring", Tag: "", ImageColor: randomHexColor(), WaitTime: "In Stock"},
	}
	return products
}

func handler(w http.ResponseWriter, r *http.Request) {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown-node"
	}

	nodeName := os.Getenv("NODE_NAME")
	if nodeName == "" {
		nodeName = "Unknown (Not in K8s / Env not set)"
	}

	podIP := os.Getenv("POD_IP")
	if podIP == "" {
		podIP = "127.0.0.1 (Local)"
	}

	tmpl, err := template.ParseFS(templatesFS, "templates/index.html")
	if err != nil {
		http.Error(w, "Error loading template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := PageData{
		Hostname:  hostname,
		NodeName:  nodeName,
		PodIP:     podIP,
		GoVersion: runtime.Version(),
		OSArch:    fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH),
		Uptime:    time.Since(startTime).Round(time.Second).String(),
		UserAgent: r.UserAgent(),

		HeroTitle: "KubeCite Flash Sale!",
		HeroDesc:  "Simulating extreme traffic spikes. Better hope your Horizontal Pod Autoscaler is configured correctly!",

		Products:  generateMockProducts(),
		CartCount: rand.Intn(5) + 1, // Random cart count 1-5 purely for UI flavor

		Time: ServerTime{
			Formatted: time.Now().Format("15:04:05 MST"),
		},
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Error executing template: "+err.Error(), http.StatusInternalServerError)
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/", handler)

	fmt.Printf("Server listening on port %s...\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
