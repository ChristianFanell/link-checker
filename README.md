# Link Checker 
This is a micro service architecture solution coded in Go for providing at least some useful information about http(s) links. 

In particual, the malicious links one should not click. The data models in the api-gateway will be improved and cover domain registrys, domain lifetime and DNS timing on the next iteration.

## API Endpoints
This application uses a DMZ pattern with LoadBalancer and ClusterIP features. It has as of now one single endpoint exposed to the outside world. 

### Check URL
Performs a comprehensive check on a given URL by combining results from multiple services.

```http
GET /check?url={url}
```

#### Query Parameters
- `url` (required): The URL to analyze (must be properly URL encoded)


#### Example (local, deployed with Docker compose)
```bash
curl "http://localhost:8080/check?url=https%3A%2F%2Fexample.com"
```

## Environment Variables

- `PORT`: Server port (default: 8080)
- `LINKDATA_BASE`: Base URL for linkdata-service
- `PHISHER_BASE`: Base URL for phisher-service
- `DATABASE_BASE`: Base URL for database service
- `CACHE_TTL_MINUTES`: Cache duration in minutes (default: 60)

## Secrets

Create a Kubernetes secret (:

```bash
kubectl create secret generic link-checker-secret \
  --from-literal=SAFE_BROWSING_API_KEY="REPLACE_WITH_SAFE_BROWSING_API_KEY" \
  --from-literal=DB_USER="REPLACE_WITH_DB_USER" \
  --from-literal=DB_PASSWORD="REPLACE_WITH_DB_PASSWORD"
```

## Error Handling

The service returns appropriate HTTP status codes:
- `400`: Invalid URL or request
- `404`: URL not found
- `500`: Internal server error
- `504`: Gateway timeout

## Development
I think this is fun stuff and will provide more features in time. 


