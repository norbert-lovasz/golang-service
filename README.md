## Inventory Service (Go)

REST + gRPC for reservations with TTL, allocation, release. In-memory store for homework.

# --- One-time setup (from project root) ---

go mod tidy # resolve deps
protoc --go_out=. --go-grpc_out=. api/inventory.proto # generate Go code from proto
go build ./... # sanity build

# --- Run services (use 2 terminals) ---

go run .\cmd\rest # start REST on :8080, metrics on :9091/metrics
go run .\cmd\grpc # (2nd terminal) start gRPC on :9090

# --- REST: create a reservation (PowerShell-native, easiest JSON) ---

$resp = Invoke-RestMethod -Method Post -Uri "http://localhost:8080/v1/reservations" `
  -ContentType "application/json" `
  -Body (@{SKU="TSH-RED-M"; Qty=1; TTLSeconds=30} | ConvertTo-Json)   # make a 30s hold
$resp # show response
$id = $resp.reservationId # save the id for next calls

# --- REST: check stock for the SKU ---

Invoke-RestMethod -Method Get -Uri "http://localhost:8080/v1/stock/TSH-RED-M" # see available/reserved/allocated

# --- REST: allocate (commit the hold) ---

Invoke-RestMethod -Method Post -Uri "http://localhost:8080/v1/allocate" `  -ContentType "application/json"`
-Body (@{ReservationId=$id} | ConvertTo-Json) # expect {"status":"allocated"}

# --- REST: release (use a fresh reservation id) ---

Invoke-RestMethod -Method Post -Uri "http://localhost:8080/v1/release" `  -ContentType "application/json"`
-Body (@{ReservationId=$id} | ConvertTo-Json) # expect {"status":"released"}

# --- REST: quick curl.exe alternatives (if you prefer curl syntax) ---

curl.exe -s "http://localhost:8080/v1/stock/TSH-RED-M" # GET stock
curl.exe -s -X POST "http://localhost:8080/v1/reservations" `  -H "Content-Type: application/json"`
-d "{\"SKU\":\"TSH-RED-M\",\"Qty\":1,\"TTLSeconds\":30}" # POST reservation (note escaping!)

# --- Metrics: open Prometheus metrics in browser or curl ---

start http://localhost:9091/metrics # view live metrics

# or

curl.exe -s http://localhost:9091/metrics | more

# --- Load test (optional) ---

wrk -t4 -c200 -d30s http://localhost:8080/v1/stock/TSH-RED-M # read test (high RPS expected)
wrk -t4 -c100 -d30s -s .\loadtest\wrk-reserve.lua http://localhost:8080 # write test (creates reservations)

# --- k6 variant (optional) ---

k6 run .\loadtest\k6-reserve.js # write test with p95/p99 latencies

# --- gRPC smoke (optional, requires grpcurl) ---

grpcurl -plaintext localhost:9090 list # list services
grpcurl -plaintext -d "{""sku"":""TSH-RED-M"",""qty"":1,""ttl_seconds"":30}" `
localhost:9090 api.Inventory/Reserve # call Reserve via gRPC
