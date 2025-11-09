#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <curl/curl.h>
#include <openssl/hmac.h>
#include <time.h>

void compute_hmac(const char *key, const char *msg, char *out_hex) {
    unsigned char *hmac;
    hmac = HMAC(EVP_sha256(), key, strlen(key),
            (unsigned char*)msg, strlen(msg), NULL, NULL);
    for (int i = 0; i < 32; i++) sprintf(out_hex + i*2, "%02x", hmac[i]);
    out_hex[64] = '\0';
}


int main(int argc, char **argv) {
    if (argc < 4) {
        fprintf(stderr, "Usage: %s <device_id> <shared_secret> <logfile>\n",
                argv[0]);
        return 1;
    }
    // Upon startup, if we don't have any files to store and forward continue on
    // If we do, add them to our list to send.
    //
    const char *device_id = argv[1];
    const char *shared_secret = argv[2];
    const char *logfile = argv[3];

    FILE *fp = fopen(logfile, "r");
    if (!fp) { perror("fopen"); return 1; }

    CURL *curl = curl_easy_init();
    if (!curl) return 1;

    char batch[8192] = {0};

    // TODO use uint32_t or uint16_t based on microcontroller architecture
    int count = 0;
    char line[256];

    while (fgets(line, sizeof(line), fp)) {
        strcat(batch, line);
        count++;
    }

    if (count > 0) {
        // Remove trailing newlines from batch
        size_t len = strlen(batch);
        while (len > 0 && (batch[len-1] == '\n' || batch[len-1] == '\r')) {
            batch[len-1] = '\0';
            len--;
        }

        char timestamp[64];
        time_t now = time(NULL);
        strftime(timestamp, sizeof(timestamp), "%Y-%m-%dT%H:%M:%SZ", gmtime(&now));

        char msg[8192];
        snprintf(msg, sizeof(msg), "%s\n%s\n%s", device_id, timestamp, batch);

        char hmac_hex[65];
        // adjust compute_hmac to take single message
        compute_hmac(shared_secret, msg, hmac_hex);  

        struct curl_slist *headers = NULL;
        headers = curl_slist_append(headers, "Content-Type: application/json");

        char auth[128];
        sprintf(auth, "Authorization: HMAC %s", hmac_hex);
        headers = curl_slist_append(headers, auth);

        char ts_header[128];
        sprintf(ts_header, "X-Timestamp: %s", timestamp);
        headers = curl_slist_append(headers, ts_header);

        char idem_header[128];
        sprintf(idem_header, "X-Idempotency-Key: %s-%s", device_id, timestamp);
        headers = curl_slist_append(headers, idem_header);

        printf("Authorization header: HMAC %s\n", hmac_hex);
        printf("X-Timestamp: %s\n", timestamp);
        printf("X-Idempotency-Key: %s-%s\n", device_id, timestamp);
        printf("Sending batch:\n%s\n", batch);

        curl_easy_setopt(curl, CURLOPT_HTTPHEADER, headers);
        curl_easy_setopt(curl, CURLOPT_URL,
                "http://localhost:8443/devices/device1/ingest");
        curl_easy_setopt(curl, CURLOPT_POSTFIELDS, batch);
        curl_easy_setopt(curl, CURLOPT_VERBOSE, 1L);

        // TODO Before sending, verify we have a connection, cellular, wifi, etc
        //      and if we don't, save to a filesystem, rotating so we dont overflow
        //      our internal storage. Upon reconnect, batch send all old data,
        //      "store and forward mode". 
        // TODO If it fails, add an exponential backoff and retry, fibonacci
        //      up to 1 hour: 1,2, 3, 5, 8, 13, 21, 34, 55, 60 minutes
        //
        CURLcode res = curl_easy_perform(curl);
        if (res != CURLE_OK)
            fprintf(stderr, "curl error: %s\n", curl_easy_strerror(res));

        curl_slist_free_all(headers);
    }


    fclose(fp);
    curl_easy_cleanup(curl);
    return 0;
}

