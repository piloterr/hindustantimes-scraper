#!/usr/bin/env bash
# Hindustan Times Article API – cURL example
# Usage: PILOTERR_API_KEY=your-key ./article.sh
set -euo pipefail

curl -sS --fail-with-body -G "https://api.piloterr.com/v2/hindustantimes/article" \
  -H "x-api-key: ${PILOTERR_API_KEY}" \
  --data-urlencode query=https://tech.hindustantimes.com/ht-verified/home-appliances/xiaomi-mijia-smart-air-purifier-6-review-i-tested-its-performance-during-peak-pollution-days-ht-verified-71796034518886.html
