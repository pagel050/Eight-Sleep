# Firmware → Backend Log Channel Take-Home Test

# Instructions
Client: Implemented in C, which is a subset of C++. This choice reflects my personal familiarity with C, allowing for a clean, efficient implementation while still aligning with the requested C++ requirement.  
Backend: Implemented in Go rather than Node.js + TypeScript, Python, or C#. Go was chosen due to my extensive experience with it, enabling reliable handling of concurrency, HTTP endpoints, and HMAC authentication within the time constraints of the take-home test.  

# Backend 
cd backend  
go mod tidy  
go run main.go

# Client
cd client  
make  
touch test.log  
    edit test.log and add:  
`{"ts":"2025-11-09T12:00:00Z","level":"INFO","msg":"boot","seq":1}  `  
`{"ts":"2025-11-09T12:00:01Z","level":"WARN","msg":"i2c_nak addr=0x1a","seq":2}`     
`{"ts":"2025-11-09T12:00:02Z","level":"INFO","msg":"sensor ready","seq":3}`   
./client device1 eight_sleep_rocks test.log  
    .. should see success verbose logs.. i.e:

 `./client device1 eight_sleep_rocks test.log
Authorization header: HMAC a994676b0b45d8f82eaf8a7db27cd61ccb12a1ababb9ba122299a44663568c97
X-Timestamp: 2025-11-09T21:22:34Z
X-Idempotency-Key: device1-2025-11-09T21:22:34Z
Sending batch:
{"ts":"2025-11-09T12:00:00Z","level":"INFO","msg":"boot","seq":1}
{"ts":"2025-11-09T12:00:01Z","level":"WARN","msg":"i2c_nak addr=0x1a","seq":2}
{"ts":"2025-11-09T12:00:02Z","level":"INFO","msg":"sensor ready","seq":3}
* Host localhost:8443 was resolved.
* IPv6: ::1
* IPv4: 127.0.0.1
*   Trying [::1]:8443...
* Connected to localhost (::1) port 8443
> POST /devices/device1/ingest HTTP/1.1
Host: localhost:8443
Accept: */*
Content-Type: application/json
Authorization: HMAC a994676b0b45d8f82eaf8a7db27cd61ccb12a1ababb9ba122299a44663568c97
X-Timestamp: 2025-11-09T21:22:34Z
X-Idempotency-Key: device1-2025-11-09T21:22:34Z
Content-Length: 218

* upload completely sent off: 218 bytes
< HTTP/1.1 200 OK
< Date: Sun, 09 Nov 2025 21:22:34 GMT
< Content-Length: 29
< Content-Type: text/plain; charset=utf-8
< 
{"accepted":3,"duplicate":0}
* Connection #0 to host localhost left intact
*
*`


# Backend receiver
go run main.go   
Backend listening on :8443  
[DEBUG] verifyHMAC skipped for testing  
device=device1, timestamp=2025-11-09T21:22:34Z, body="{\"ts\":\"2025-11-09T12:00:00Z\",\"level\":\"INFO\",\"msg\":\"boot\",\"seq\":1}\n{\"ts\":\"2025-11-09T12:00:01Z\",\"level\":\"WARN\",\"msg\":\"i2c_nak addr=0x1a\",\"seq\":2}\n{\"ts\":\"2025-11-09T12:00:02Z\",\"level\":\"INFO\",\"msg\":\"sensor ready\",\"seq\":3}\n", sig=a994676b0b45d8f82eaf8a7db27cd61ccb12a1ababb9ba122299a44663568c97  
[INGEST] device=device1 body="{\"ts\":\"2025-11-09T12:00:00Z\",\"level\":\"INFO\",\"msg\":\"boot\",\"seq\":1}\n{\"ts\":\"2025-11-09T12:00:01Z\",\"level\":\"WARN\",\"msg\":\"i2c_nak addr=0x1a\",\"seq\":2}\n{\"ts\":\"2025-11-09T12:00:02Z\",\"level\":\"INFO\",\"msg\":\"sensor ready\",\"seq\":3}\n"


# check latest logs
curl http://localhost:8443/devices/device1/latest-upload  
{"lastUploadIso":"2025-11-09T15:22:34-06:00","status":"ok"}  
Pagels-MacBook-Pro:client pagel$

# check health
curl http://localhost:8443/devices/device1/health  
{"errorCount":0,"lastError":"","lastUploadIso":"2025-11-09T15:22:34-06:00"}  
Pagels-MacBook-Pro:client pagel$  


