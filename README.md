# Webhooker

#### Daniel Martel's implementation of https://gist.github.com/ccampo133/8fd7543338111c4d492b74ec299b2e89

## 📁 Project Structure

```
webhooker/
├── cmd/
│   └── webhooker/
│       └── main.go                 # Application entry point
├── internal/                       # Private application code
│   ├── api/
│   │   └── server.go               # HTTP server setup and routing
│   ├── config/
│   │   └── config.go               # Configuration management
│   ├── handlers/                   # HTTP request handlers
│   │   ├── order_handler.go        # Order endpoints
│   │   ├── webhook_handler.go      # Webhook endpoints
│   │   └── utils.go                # Handler utilities
│   ├── models/                     # Data models and types
│   │   ├── models.go               # Core domain models
│   │   └── errors.go               # Error definitions
│   ├── services/                   # Business logic layer
│   │   ├── order_service.go        # Order business logic
│   │   ├── webhook_service.go      # Webhook management
│   │   └── notifier_service.go     # Webhook notification logic
│   └── store/
│       └── webhook_store.go        # Data storage layer
├── go.mod                          # Go module definition
├── go.sum                          # Dependency checksums
├── README.md                       # Documentation
└── test_webhooks.sh                # Test script
```

## 🏗️ Structure Explained

1. **Handlers** (`internal/handlers/`)
   - HTTP request/response handling
   - Input validation and error formatting
   - No business logic

2. **Services** (`internal/services/`)
   - Business logic and rules
   - Orchestration between components
   - Domain validations

3. **Store** (`internal/store/`)
   - Data persistence abstraction
   - Thread-safe operations
   - Could easily be replaced with a database

4. **Models** (`internal/models/`)
   - Domain entities and value objects
   - Request/Response DTOs
   - Shared error definitions

5. **Config** (`internal/config/`)
   - Centralized configuration
   - Environment variable management

## 🚀 Getting Started

### Setup and Run

```bash
go mod tidy

go run cmd/webhooker/main.go

# Or build and run
go build -o webhooker cmd/webhooker/main.go
./webhooker
```

## 📝 Configuration Management

The service uses environment variables:

```bash
# Run with custom configuration
SERVER_ADDRESS=:3000 go run cmd/webhooker/main.go

# Or use a .env file
source .env && go run cmd/webhooker/main.go
```


## 🧪 Testing Strategy

```
chmod +x test_webhooks.sh

./test_webhooks.sh
```

You can also easily add unit tests:

```go
// internal/services/order_service_test.go
func TestCreateOrder(t *testing.T) {
    // Mock the notifier
    mockNotifier := &MockWebhookNotifier{}
    service := NewOrderService(mockNotifier)
    
    // Test order creation
    req := models.OrderRequest{
        CustomerName: "Test Customer",
        TotalAmount: 100.00,
    }
    
    order, err := service.CreateOrder(req)
    assert.NoError(t, err)
    assert.NotEmpty(t, order.ID)
}
```

## 🏭 Production Evolution

### Easy Enhancements

1. **Add Database** - Replace `store/webhook_store.go`:
   ```go
   type WebhookStore interface {
       Add(url string) models.Webhook
       Delete(id string) error
       GetAll() []models.Webhook
   }
   
   type PostgresStore struct {
       db *sql.DB
   }
   ```

2. **Add Authentication** - Use middleware (go-chi, gorilla/mux or custom):
   ```go
   // internal/middleware/auth.go
   func AuthMiddleware(next http.Handler) http.Handler {
       // JWT validation
   }
   ```

3. **Add Metrics** - Instrument services:
   ```go
   // internal/services/metrics_service.go
   var (
       ordersCreated = prometheus.NewCounter(...)
       webhooksSent = prometheus.NewCounter(...)
   )
   ```