#!/bin/sh
set -eu

# Trust the CA cert for HTTPS
mkdir -p ~/.mc/certs/CAs/
cp /certs/CAs/ca.crt ~/.mc/certs/CAs/

mcli alias set local "https://silo-file-service:9000" "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD"

mcli mb --ignore-existing "local/$SILO_BUCKET"

# Creates the user, or updates the secret if it already exists
mcli admin user add local "$SILO_ACCESS_KEY" "$SILO_SECRET_KEY"

cat > /tmp/pouch-file-service.json <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": ["s3:GetObject", "s3:PutObject", "s3:DeleteObject", "s3:ListBucket"],
      "Resource": ["arn:aws:s3:::$SILO_BUCKET", "arn:aws:s3:::$SILO_BUCKET/*"]
    }
  ]
}
EOF

# Creates the policy, or overwrites it with the current version
mcli admin policy create local pouch-file-service /tmp/pouch-file-service.json

# Attach only if not already attached (no grep in this image)
USER_INFO=$(mcli admin user info local "$SILO_ACCESS_KEY")
case "$USER_INFO" in
  *pouch-file-service*) echo "Policy already attached." ;;
  *) mcli admin policy attach local pouch-file-service --user "$SILO_ACCESS_KEY" ;;
esac
