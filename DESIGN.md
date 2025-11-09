# Assumptions
Each device has a unique device ID and a shared secret w/backend
Logs are stored locally, i.e test.log
Backend runs locally and reachable over HTTP
Log messages are newline delimitted JSON
Time synch is used for verification
    Backed relaxes strict verification for take home test

# Protocol Choice
HTTP POST from client->backend
Endpoints: POST, GET: latest-uplooad, health

# Security Choice
HMAC with device ID + timestamp
Idemptotency header prevents duplicate processing of same batch

# Reliability
Batch send to reduce overhead
retires upon failure
health tracking
graceful shotdown

# Skipped stretch goals
persistence of logs on backend
metrics collectoin 
compression (gzip)

# What I'd do with more time as a professional
More robust backoff retry logic, exponential, and random sending time delay
to avoid all devices spamming server
Add metrics collection for health and failures
strict timestamp based HMAC validation for production quality
Add unit tests for both client and backend (go test)

