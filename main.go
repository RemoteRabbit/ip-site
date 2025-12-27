package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

//go:embed templates/*
var templates embed.FS

//go:embed static/*
var static embed.FS

var (
	tmpl   *template.Template
	rdb    *redis.Client
	ctx    = context.Background()
	useRedis bool
)

func init() {
	tmpl = template.Must(template.ParseFS(templates, "templates/*.html"))
}

func initRedis() {
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		log.Println("REDIS_URL not set, running without cache")
		return
	}

	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Printf("Failed to parse REDIS_URL: %v, running without cache", err)
		return
	}

	rdb = redis.NewClient(opt)

	// Test connection
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Printf("Failed to connect to Redis: %v, running without cache", err)
		rdb = nil
		return
	}

	useRedis = true
	log.Println("Redis cache enabled")
}

func main() {
	initRedis()

	http.Handle("/static/", http.FileServer(http.FS(static)))
	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/api/ips", handleIPsAPI)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server listening on http://127.0.0.1:%s\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		fmt.Println(err)
	}
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(r.URL.Path, "/")

	if path == "" {
		octets := make([]int, 256)
		for i := range octets {
			octets[i] = i
		}
		tmpl.ExecuteTemplate(w, "index.html", map[string]any{
			"Octets": octets,
		})
		return
	}

	parts := strings.SplitN(path, "/", 2)
	first, err := strconv.Atoi(parts[0])
	if err != nil || first < 0 || first > 255 {
		http.NotFound(w, r)
		return
	}

	groups := make([]map[string]any, 256)
	for i := range groups {
		groups[i] = map[string]any{
			"First":  first,
			"Second": i,
		}
	}

	data := map[string]any{
		"First":  first,
		"Groups": groups,
	}

	if len(parts) > 1 {
		targetParts := strings.Split(parts[1], ".")
		if len(targetParts) == 3 {
			second, _ := strconv.Atoi(targetParts[0])
			third, _ := strconv.Atoi(targetParts[1])
			fourth, _ := strconv.Atoi(targetParts[2])
			if second >= 0 && second <= 255 && third >= 0 && third <= 255 && fourth >= 0 && fourth <= 255 {
				data["TargetSecond"] = second
				data["TargetThird"] = third
				data["TargetFourth"] = fourth
				data["TargetIP"] = fmt.Sprintf("%d.%d.%d.%d", first, second, third, fourth)
			}
		}
	}

	tmpl.ExecuteTemplate(w, "octet.html", data)
}

func handleIPsAPI(w http.ResponseWriter, r *http.Request) {
	first, err := strconv.Atoi(r.URL.Query().Get("first"))
	if err != nil || first < 0 || first > 255 {
		http.Error(w, "invalid first octet", http.StatusBadRequest)
		return
	}

	second, err := strconv.Atoi(r.URL.Query().Get("second"))
	if err != nil || second < 0 || second > 255 {
		http.Error(w, "invalid second octet", http.StatusBadRequest)
		return
	}

	startThird := 0
	if s := r.URL.Query().Get("startThird"); s != "" {
		startThird, _ = strconv.Atoi(s)
	}

	count := 16
	if c := r.URL.Query().Get("count"); c != "" {
		count, _ = strconv.Atoi(c)
	}

	cacheKey := fmt.Sprintf("ips:%d:%d:%d:%d", first, second, startThird, count)

	// Try cache first
	if useRedis {
		if cached, err := rdb.Get(ctx, cacheKey).Result(); err == nil {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-Cache", "HIT")
			w.Write([]byte(cached))
			return
		}
	}

	// Generate IPs
	endThird := startThird + count
	if endThird > 256 {
		endThird = 256
	}

	ips := make([]string, 0, count*256)
	for third := startThird; third < endThird; third++ {
		for fourth := 0; fourth <= 255; fourth++ {
			ips = append(ips, fmt.Sprintf("%d.%d.%d.%d", first, second, third, fourth))
		}
	}

	response := map[string]any{
		"ips":       ips,
		"nextThird": endThird,
		"hasMore":   endThird < 256,
	}

	jsonData, _ := json.Marshal(response)

	// Cache the result (IPs never change, cache forever)
	if useRedis {
		rdb.Set(ctx, cacheKey, jsonData, 24*time.Hour)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Cache", "MISS")
	w.Write(jsonData)
}
