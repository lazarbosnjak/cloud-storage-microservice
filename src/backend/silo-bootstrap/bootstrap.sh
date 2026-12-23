#!/bin/sh
set -eu

mcli alias set local "http://silo-file-service:9000" "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD"

mcli mb --ignore-existing "local/$SILO_BUCKET"

if ! mcli admin user list local | grep -q "^$SILO_ACCESS_KEY"; then
  mcli admin user add local "$SILO_ACCESS_KEY" "$SILO_SECRET_KEY"
fi

POLICY=$(printf '%s' "{\"Version\":\"2012-10-17\",\"Statement\":[{\"Effect\":\"Allow\",\"Action\":[\"s3:GetObject\",\"s3:PutObject\",\"s3:DeleteObject\",\"s3:ListBucket\"],\"Resource\":[\"arn:aws:s3:::$SILO_BUCKET\",\"arn:aws:s3:::$SILO_BUCKET/*\"]}]}")

if ! mcli admin policy list local | grep -q "^pouch-file-service"; then
  mcli admin policy add local pouch-file-service "$POLICY"
fi

mcli admin policy attach local pouch-file-service --user "$SILO_ACCESS_KEY" || true
