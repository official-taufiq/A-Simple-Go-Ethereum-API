# ⚡ Ethereum Balance & Transaction API (Go)

A lightweight HTTP API written in **Go** that connects to an **Ethereum node** and exposes endpoints to:

- 🔍 Fetch an account’s ETH balance
- 💸 Send Ethereum transactions

Built using Go’s standard `net/http` package and the official **go-ethereum** client.

---

## 🚀 Features

- Native Go HTTP server (no external web framework)
- Ethereum node connectivity via `ethclient`
- Clean configuration-based handler structure
- Environment-based node configuration
- Simple and extensible API design

---

## 🛠 Tech Stack

- **Go**
- **go-ethereum (`ethclient`)**
- **net/http**

---

## ⚙️ Environment Configuration

The application expects the Ethereum node RPC URL to be provided via an environment variable.

### Required Environment Variables

```env
NODE_API_URL=https://mainnet.infura.io/v3/YOUR_API_KEY
```
You can use testnet too

```env
NODE_API_URL=https://sepolia.infura.io/v3/YOUR_API_KEY
```

---
## 🐳 Run with Docker (Prebuilt Image)

Run with default node api url

```bash
docker run -p 8000:8000 taufiq0fficial/simple-eth-api-in-go:latest
```
Or with your own node api url (recommended)

```bash
docker run -p 8000:8000 \
  -e NODE_API_URL=https://mainnet.infura.io/v3/YOUR_API_KEY \
  taufiq0fficial/simple-eth-api-in-go:latest
```
## ▶️ Running Locally (Without Docker)

Set the environment variable:

```bash
export NODE_API_URL="https://mainnet.infura.io/v3/YOUR_API_KEY"
```

Or on Windows (PowerShell):

```powershell
$env:NODE_API_URL="https://mainnet.infura.io/v3/YOUR_API_KEY"
```

Run the server:

```bash
go run main.go
```

---

Server output:

```text
Connected to Ethereum node!!
Starting Server on port :8000
```

---

## 🌐 API Endpoints

### 🔍 Get Balance

```http
GET /getbalance/{address}
```

**Example:**

```bash
curl http://localhost:8000/getbalance/0x742d35Cc6634C0532925a3b844Bc454e4438f44e
```

---

### 💸 Send Transaction

```http
POST /send
```
**Example:**

```bash
curl localhost:8000/send  -H "Content-Type: application/json" -d '{
    "recipientAddress": "0x742d35Cc6634C0532925a3b844Bc454e4438f44e",
    "amount": "0.05",
    "privatekey": "1234567890abcdefghijk1234567890lmnopqrstuvwxyz"
}'
```

---

## 🔐 Security Considerations

- Never hardcode private keys
- Use environment variables or secret managers
- Validate Ethereum addresses
- Add timeouts and rate limiting for production

---

## 📜 License

MIT License
