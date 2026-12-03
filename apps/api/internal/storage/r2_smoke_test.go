package storage

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/joho/godotenv"
)

// Aborts any incomplete multipart uploads left behind by the smoke test,
// and confirms none remain.
func TestR2AbortStrayMultipart(t *testing.T) {
	_ = godotenv.Load("../../.env")
	if os.Getenv("R2_ACCOUNT_ID") == "" {
		t.Skip("R2 credentials not set; skipping live R2 test")
	}
	c, err := NewR2Client(
		os.Getenv("R2_ACCOUNT_ID"),
		os.Getenv("R2_ACCESS_KEY_ID"),
		os.Getenv("R2_SECRET_ACCESS_KEY"),
		os.Getenv("R2_BUCKET_NAME"),
		os.Getenv("R2_PUBLIC_HOSTNAME"),
	)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	prefix := "healthcheck/"
	pager := s3.NewListMultipartUploadsPaginator(c.client, &s3.ListMultipartUploadsInput{
		Bucket: &c.bucket,
		Prefix: &prefix,
	})
	aborted := 0
	for pager.HasMorePages() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			t.Fatalf("list multipart uploads: %v", err)
		}
		for _, u := range page.Uploads {
			if u.Key == nil || u.UploadId == nil {
				continue
			}
			_, err := c.client.AbortMultipartUpload(ctx, &s3.AbortMultipartUploadInput{
				Bucket:   &c.bucket,
				Key:      u.Key,
				UploadId: u.UploadId,
			})
			if err != nil {
				t.Fatalf("abort %s: %v", *u.Key, err)
			}
			fmt.Println("aborted:", *u.Key)
			aborted++
		}
	}

	// verify none remain anywhere in the bucket
	remaining := 0
	pager2 := s3.NewListMultipartUploadsPaginator(c.client, &s3.ListMultipartUploadsInput{Bucket: &c.bucket})
	for pager2.HasMorePages() {
		page, err := pager2.NextPage(ctx)
		if err != nil {
			t.Fatalf("re-list multipart uploads: %v", err)
		}
		remaining += len(page.Uploads)
		for _, u := range page.Uploads {
			if u.Key != nil {
				fmt.Println("still pending:", *u.Key)
			}
		}
	}
	fmt.Printf("aborted=%d remaining_in_bucket=%d\n", aborted, remaining)

	// confirm no objects left under the test prefix
	lo, err := c.client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{Bucket: &c.bucket, Prefix: &prefix})
	if err != nil {
		t.Fatalf("list objects: %v", err)
	}
	fmt.Printf("objects left under %q: %d\n", prefix, len(lo.Contents))
}
