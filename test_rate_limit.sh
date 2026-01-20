#!/bin/bash

TOKEN="eyJhbGciOiJSUzI1NiIsInR5cCIgOiAiSldUIiwia2lkIiA6ICJERTNDTW1rUE5TTTdjVzFRNGdMa1JZUUxHYUFQaXpJdkp3R1dWRzN1Rmw4In0.eyJleHAiOjE3NjgzMTQzMTksImlhdCI6MTc2ODMxNDAxOSwianRpIjoiYTlhYjNmMDItZDA1OS00MzJkLWJiZmQtMDI4OWNhNzQyMDlmIiwiaXNzIjoiaHR0cDovLzEyNy4wLjAuMTo4MDgwL3JlYWxtcy90cmF2ZWwtam91cm5hbCIsInN1YiI6IjQ0ZTg2ZTdhLWYxN2QtNGY3My04NzJmLWQzYmRjNjNmOTMzMSIsInR5cCI6IkJlYXJlciIsImF6cCI6InRyYXZlbC1hcHAiLCJzZXNzaW9uX3N0YXRlIjoiZWRhNTk3YzEtZjVlYy00MDAwLWE2NWQtM2QzNzA1MWM3MmY0IiwiYWNyIjoiMSIsImFsbG93ZWQtb3JpZ2lucyI6WyIqIl0sInJlYWxtX2FjY2VzcyI6eyJyb2xlcyI6WyJub3JtYWxfdXNlciJdfSwic2NvcGUiOiJlbWFpbCBwcm9maWxlIiwic2lkIjoiZWRhNTk3YzEtZjVlYy00MDAwLWE2NWQtM2QzNzA1MWM3MmY0IiwiZW1haWxfdmVyaWZpZWQiOnRydWUsInByZWZlcnJlZF91c2VybmFtZSI6InRlc3R1c2VyIiwiZW1haWwiOiJ1c2VyQHRlc3QuY29tIn0.T93LYnXBGw0TKuTaKPPdNgBEepxxPLpjJlE-sKQToMMPcVlwFaxMX7I4XNo4FJsP1w7e0GwpMIfPU3z5OlkmgqoqVbKGozN3hKz6cJczGvlc6ddm-x7GrFMHuiiMP6GxzgTrz1PvXvFimQi_WM8yS_2RdBtNZcCWHETlx54sbLPW-xq1FD7GX5n_gVaqBxEt9ZmNOwKTWyCEb-yUnaRK9aCC0ZysKY-gdkbRDTmLoPEflkXH3J49BckI8DGnH5rt_KqzRjltpLQMyJ2LM9fXMEYbQJsMJwFmCMNw_gC23AbVelO6kxzu3N13xhbZhO8efo5BbIZeLX0c3yYHn97Dkw"

echo "Testing rate limit (10 requests per 60 seconds)..."
echo "=============================================="

for i in {1..15}; do
  response=$(curl -s -w "\nHTTP_CODE:%{http_code}" \
    -H "Authorization: Bearer $TOKEN" \
    http://localhost:8000/waypoints)
  
  http_code=$(echo "$response" | grep "HTTP_CODE" | cut -d: -f2)
  
  echo "Request $i: HTTP $http_code"
  
  if [ "$http_code" == "429" ]; then
    echo "✓ Rate limit working! Request blocked."
  fi
  
done

echo "=============================================="
echo "Test complete. First 10 should be 200, rest 429"
