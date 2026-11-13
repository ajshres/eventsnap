#!/bin/sh
# Waits for Garage, then applies CORS and lifecycle rules matching production (TR-7, NFR-10).
set -eu

ENDPOINT="${S3_ENDPOINT:-http://garage:3900}"
BUCKET="${S3_BUCKET:?S3_BUCKET is required}"
S3="aws --endpoint-url $ENDPOINT s3api"

echo "Waiting for Garage at $ENDPOINT ..."
i=0
until $S3 head-bucket --bucket "$BUCKET" >/dev/null 2>&1; do
  i=$((i + 1))
  if [ "$i" -ge 60 ]; then
    echo "Garage or bucket '$BUCKET' not ready after 60 tries" >&2
    exit 1
  fi
  sleep 2
done
echo "Bucket '$BUCKET' is ready."

echo "Applying CORS ..."
$S3 put-bucket-cors --bucket "$BUCKET" --cors-configuration file:///init/cors.json

echo "Applying lifecycle (abort incomplete multipart after 1 day, expire at 90 days, expire zips/ after 1 day) ..."
$S3 put-bucket-lifecycle-configuration --bucket "$BUCKET" --lifecycle-configuration file:///init/lifecycle.json

echo "Trying to turn on versioning (TR-7). Garage may not support it; that is reported, not fatal."
if $S3 put-bucket-versioning --bucket "$BUCKET" --versioning-configuration Status=Enabled >/dev/null 2>&1; then
  echo "Versioning: enabled."
else
  echo "Versioning: NOT supported by this server. Test versioning on a real AWS dev bucket instead."
fi

echo "s3-init done."
