# Media Storage

Converso Whatsapp Api GO media file storage system. Supports MinIO, Amazon S3 and other S3-compatible services.

## 📋 Index

- [Overview](#overview)
- [Configuration](#configuration)
- [File Structure](#file-structure)
- [Presigned URLs](#presigned-urls)
- [Compatible Providers](#compatible-providers)
- [Practical Examples](#practical-examples)
- [Good Practices](#good-practices)

---

## Overview

Converso Whatsapp Api GO stores media files (images, videos, audios, documents) in **object storage** compatible with S3. This includes services like MinIO, Amazon S3, Backblaze B2, DigitalOcean Spaces and others.

### Why Object Storage?

**Advantages**:
- ✅ Scalable: supports terabytes or petabytes of data
- ✅ Distributed: high availability and redundancy
- ✅ Cost-effective: competitive prices compared to traditional storage
- ✅ CDN integration: fast access globally
- ✅ Lifecycle policies: automatic cleanup of old files

**Compared to local storage (disk)**:
- ❌ Local storage does not scale horizontally
- ❌ Risk of data loss if server fails
- ❌ Complicates deployments in clusters
- ❌ No geographic redundancy

### Architecture
```
┌─────────────┐
│  WhatsApp   │ Envia mídia
└──────┬──────┘
       │
       ▼
┌──────────────┐
│ Converso Whatsapp Api GO │ Recebe arquivo
└──────┬───────┘
       │
       ▼
┌──────────────────────────────────────┐
│      MediaStorage Interface           │
└───────────────┬──────────────────────┘
                │
                ▼
┌─────────────────────────────────────┐
│       MinIO Storage Impl             │
│  (S3-Compatible Object Storage)      │
└───────────────┬─────────────────────┘
                │
                ▼
    ┌───────────────────────┐
    │   MinIO Server        │
    │   (ou S3, B2, etc)    │
    └───────────────────────┘
                │
                ▼
        ┌──────────────┐
        │  Bucket      │
        │  converso-whatsapp-api-  │
        │  go-medias/  │
        └──────────────┘
```
---

## Configuration

### Environment Variables
```env
# MinIO/S3 Endpoint
MINIO_ENDPOINT=s3.amazonaws.com

# Credentials
MINIO_ACCESS_KEY=sua-access-key
MINIO_SECRET_KEY=sua-secret-key

# Bucket
MINIO_BUCKET=converso-whatsapp-api-go-media

# Region (for AWS S3)
MINIO_REGION=us-east-1

# Use SSL (true/false)
MINIO_USE_SSL=true
```
### Example: MinIO Local (Docker)
```bash
# Run MinIO server
docker run -d   --name minio   -p 9000:9000   -p 9001:9001   -e MINIO_ROOT_USER=admin   -e MINIO_ROOT_PASSWORD=password   -v minio_data:/data   minio/minio server /data --console-address ":9001"

# Create bucket via mc (MinIO Client)
docker run --rm   --network host   minio/mc alias set local http://localhost:9000 admin password

docker run --rm   --network host   minio/mc mb local/converso-whatsapp-api-go-media

# .env
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY=admin
MINIO_SECRET_KEY=password
MINIO_BUCKET=converso-whatsapp-api-go-media
MINIO_REGION=us-east-1
MINIO_USE_SSL=false
```
**Web Console Access**: http://localhost:9001

### Example: AWS S3
```env
MINIO_ENDPOINT=s3.amazonaws.com
MINIO_ACCESS_KEY=AKIAIOSFODNN7EXAMPLE
MINIO_SECRET_KEY=wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY
MINIO_BUCKET=meu-bucket-converso-whatsapp-api
MINIO_REGION=us-east-1
MINIO_USE_SSL=true
```
### Example: Backblaze B2
```env
MINIO_ENDPOINT=s3.us-west-004.backblazeb2.com
MINIO_ACCESS_KEY=sua-key-id
MINIO_SECRET_KEY=sua-application-key
MINIO_BUCKET=meu-bucket
MINIO_REGION=us-west-004
MINIO_USE_SSL=true
```
### Example: DigitalOcean Spaces
```env
MINIO_ENDPOINT=nyc3.digitaloceanspaces.com
MINIO_ACCESS_KEY=sua-spaces-key
MINIO_SECRET_KEY=sua-spaces-secret
MINIO_BUCKET=meu-space
MINIO_REGION=nyc3
MINIO_USE_SSL=true
```
---

## File Structure

### Organization

Files are stored with an organized structure:
```
bucket-name/
└── converso-whatsapp-api-go-medias/
    ├── image-abc123.jpg
    ├── video-def456.mp4
    ├── audio-ghi789.ogg
    └── document-jkl012.pdf
```
### File Path

All files are automatically stored in the `converso-whatsapp-api-go-medias/` directory:

**Examples**:
- File: `photo-123.jpg` → Path: `converso-whatsapp-api-go-medias/photo-123.jpg`
- File: `video-456.mp4` → Path: `converso-whatsapp-api-go-medias/video-456.mp4`
- File: `document-789.pdf` → Path: `converso-whatsapp-api-go-medias/document-789.pdf`

---

## Signature URLs

### What are they?

**Presigned URLs** are temporary URLs that allow access to private files without exposing your access credentials.

**Features**:
- ✅ Valid for a limited time (default: 7 days)
- ✅ No additional authentication required
- ✅ Cryptographically signed for security
- ✅ Can be shared publicly during the validity period

### How They Work

When you store or request access to a file, Converso Whatsapp Api GO automatically generates a presigned URL valid for 7 days.

**Example of designated URL**:
```
https://s3.amazonaws.com/converso-whatsapp-api-go-media/converso-whatsapp-api-go-medias/photo-123.jpg?
X-Amz-Algorithm=AWS4-HMAC-SHA256&
X-Amz-Credential=AKIAIOSFODNN7EXAMPLE%2F20250111%2Fus-east-1%2Fs3%2Faws4_request&
X-Amz-Date=20250111T100000Z&
X-Amz-Expires=604800&
X-Amz-SignedHeaders=host&
X-Amz-Signature=abc123def456...
```
### Validity

**Expiration time**: 7 days (168 hours)

**After expiration**:
- The URL returns error `403 Forbidden`
- It is necessary to generate a new URL through the API

---

## Compatible Providers

### Amazon S3

**Configuration**:
```env
MINIO_ENDPOINT=s3.amazonaws.com
MINIO_REGION=us-east-1
MINIO_USE_SSL=true
```
**Advantages**:
- ✅ Most reliable and tested
- ✅ Integration with CloudFront (CDN)
- ✅ Advanced Lifecycle policies
- ✅ Object versioning

**Disadvantages**:
- ❌ More expensive than alternatives
- ❌ Vendor lock-in

### MinIO (Self-hosted)

**Configuration**:
```env
MINIO_ENDPOINT=minio.meu-dominio.com:9000
MINIO_REGION=us-east-1
MINIO_USE_SSL=true
```
**Advantages**:
- ✅ Free (self-hosted)
- ✅ Full control
- ✅ Compatible with S3 API
- ✅ Good for development

**Disadvantages**:
- ❌ You manage infrastructure
- ❌ Requires HA configuration

### Backblaze B2

**Configuration**:
```env
MINIO_ENDPOINT=s3.us-west-004.backblazeb2.com
MINIO_REGION=us-west-004
MINIO_USE_SSL=true
```
**Advantages**:
- ✅ Much cheaper than S3 (1/4 of the price)
- ✅ Free egress (up to 3x storage)
- ✅ S3-compatible

**Disadvantages**:
- ❌ Does not support bucket policies (uses presigned URLs)
- ❌ Fewer integrations than AWS

### DigitalOcean Spaces

**Configuration**:
```env
MINIO_ENDPOINT=nyc3.digitaloceanspaces.com
MINIO_REGION=nyc3
MINIO_USE_SSL=true
```
**Advantages**:
- ✅ Fixed price ($5/month for 250GB)
- ✅ CDN included
- ✅ Easy configuration

**Disadvantages**:
- ❌ 250GB limit on basic plan
- ❌ Fewer features than S3

### Wasabi

**Configuration**:
```env
MINIO_ENDPOINT=s3.wasabisys.com
MINIO_REGION=us-east-1
MINIO_USE_SSL=true
```
**Advantages**:
- ✅ No egress cost
- ✅ Competitive price
- ✅ S3-compatible

---

## Practical Examples

### 1. Media Upload

When WhatsApp receives an image, video or document:
1. Converso Whatsapp Api GO downloads the file
2. Automatically stores in the configured object storage
3. Generate a designated access URL
4. The URL is included in the API or event response

### 2. Access to Stored Media

To access an already stored file:
- Use the assigned URL returned during upload
- If the URL has expired (>7 days), request a new one via the API

### 3. Cleaning Old Files

Configure lifecycle policies on your provider to automatically delete old files:
- **AWS S3**: Configure lifecycle rules in the console
- **MinIO**: Use the `mc ilm` command to configure policies
- **Other**: Consult the provider's documentation

---

## Good Practices

### 1. Use Unique File Names

Generate unique names for each file to avoid overwriting existing files:

**❌ Avoid**: Using generic names like `photo.jpg`, `video.mp4`

**✅ Recommended**: Use unique identifiers such as UUID or timestamp:
- `photo-abc123-def456-ghi789.jpg`
- `video-20250111-103045.mp4`
- `document-550e8400-e29b-41d4.pdf`

### 2. Configure Correct Content-Type

Converso Whatsapp Api GO automatically configures the Content-Type based on the file extension:
- `.jpg`, `.jpeg` → `image/jpeg`
- `.png` → `image/png`
- `.mp4` → `video/mp4`
- `.pdf` → `application/pdf`
- `.ogg` → `audio/ogg`

### 3. Implement Lifecycle Policies

**AWS S3**:
```json
{
  "Rules": [
    {
      "Id": "delete-old-media",
      "Status": "Enabled",
      "Prefix": "converso-whatsapp-api-go-medias/",
      "Expiration": {
        "Days": 30
      }
    }
  ]
}
```
**MinIO**:
```bash
mc ilm add local/converso-whatsapp-api-go-media   --prefix "converso-whatsapp-api-go-medias/"   --expiry-days 30
```
### 4. Use CDN for Distribution

**CloudFront (AWS)**:
1. Create CloudFront distribution
2. Point origin to S3 bucket
3. URLs are: `https://d123456.cloudfront.net/converso-whatsapp-api-go-medias/photo.jpg`

**DigitalOcean Spaces CDN** (automatic):
```
https://bucket-name.nyc3.cdn.digitaloceanspaces.com/file.jpg
```
### 5. Monitor Usage and Costs
```bash
# AWS S3 - Total bucket size
aws s3 ls s3://bucket-name --recursive --summarize | grep "Total Size"

# MinIO
mc du local/converso-whatsapp-api-go-media
```
### 6. Compress Images When Possible

To reduce storage and transfer costs:
- Compress images before storing
- Use modern formats like WebP when possible
- Adjust JPEG quality to 80-90% (reduces size without significant loss of quality)

### 7. Monitor Usage and Costs

Regularly monitor:
- Total bucket size
- Number of files stored
- Monthly storage and transfer costs
- Presigned URLs that have expired

---

## Troubleshooting

### Error: "failed to create MinIO client"

**Cause**: Incorrect credentials or endpoint.

**Solution**:
```bash
# Test connection to MC
mc alias set test https://endpoint access-key secret-key
mc ls test
```
### Error: "bucket does not exist"

**Cause**: Bucket was not created.

**Solution**:
```bash
# Create bucket
mc mb test/converso-whatsapp-api-go-media

# Or via AWS CLI
aws s3 mb s3://converso-whatsapp-api-go-media
```
### URLs return 403 Forbidden

**Cause 1**: Presigned URL has expired (>7 days).

**Solution**: Generate new URL with `GetURL()`.

**Cause 2**: Incorrect Bucket policy.

**Solution**: Use presigned URLs (they work regardless of bucket policy).

### Very slow upload

**Cause**: Network latency for distant region.

**Solution**:
1. Use the region closest to the server
2. Use multipart upload for large files (>5MB)
3. Configure appropriate timeout

---

## Next Steps

- [Events System](./events-system.md) - Receive upload notifications
- [QR Code Connection](./qrcode-connection.md) - WhatsApp Authentication
- [Multi-Device](./multi-device.md) - Multi-Device Support
- [Messaging API](../api-guides/api-messages.md) - Send media via API

---

**Documentation generated for Converso Whatsapp Api GO v1.0**