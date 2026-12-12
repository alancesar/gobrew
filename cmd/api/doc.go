// Command api serves the gobrew HTTP API backed by PostgreSQL and an
// S3-compatible object storage. It reads DATABASE_URL, S3_ENDPOINT,
// S3_ACCESS_KEY, S3_SECRET_KEY and S3_BUCKET (all required), and the optional
// S3_REGION and API_ADDR.
package main
