package storage

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/joho/godotenv"
)

// Uploads a probe object, then requests it WITHOUT credentials to determine
// whether the bucket is publicly readable. Cleans up afterwards.
func TestR2PublicAccessProbe(t *testing.T) {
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

	key := "healthcheck/public-probe.txt"
	body := "public access probe"
	if err := c.PutObject(ctx, "healthcheck", "public-probe", ".txt", strings.NewReader(body)); err != nil {
		t.Fatalf("put probe: %v", err)
	}
	defer func() {
		if err := c.DeleteObjectByKey(ctx, key); err != nil {
			t.Logf("cleanup failed: %v", err)
		} else {
			fmt.Println("cleanup: probe object deleted")
		}
	}()

	origin := fmt.Sprintf("https://%s.r2.cloudflarestorage.com/%s/%s", os.Getenv("R2_ACCOUNT_ID"), c.bucket, key)

	// 1. anonymous GET (no AWS signature at all)
	req, _ := http.NewRequest(http.MethodGet, origin, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("anon GET: %v", err)
	}
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
	resp.Body.Close()
	fmt.Printf("anonymous GET  -> %d %s\n", resp.StatusCode, firstLine(string(b)))

	// 2. anonymous HEAD
	req, _ = http.NewRequest(http.MethodHead, origin, nil)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("anon HEAD: %v", err)
	}
	resp.Body.Close()
	fmt.Printf("anonymous HEAD -> %d\n", resp.StatusCode)

	// 3. bucket policy / ACL / public-access-block introspection
	fmt.Println("--- R2 bucket-level introspection ---")

	out, err := c.client.GetBucketPolicy(ctx, &s3.GetBucketPolicyInput{Bucket: &c.bucket})
	if err != nil {
		fmt.Printf("GetBucketPolicy      -> error: %s\n", tail(err.Error()))
	} else if out.Policy != nil {
		fmt.Printf("GetBucketPolicy      -> policy: %s\n", *out.Policy)
	}

	ps, err := c.client.GetBucketPolicyStatus(ctx, &s3.GetBucketPolicyStatusInput{Bucket: &c.bucket})
	if err != nil {
		fmt.Printf("GetBucketPolicyStatus-> error: %s\n", tail(err.Error()))
	} else if ps.PolicyStatus != nil {
		fmt.Printf("GetBucketPolicyStatus-> IsPublic=%v\n", ps.PolicyStatus.IsPublic)
	}

	acl, err := c.client.GetBucketAcl(ctx, &s3.GetBucketAclInput{Bucket: &c.bucket})
	if err != nil {
		fmt.Printf("GetBucketAcl         -> error: %s\n", tail(err.Error()))
	} else {
		fmt.Printf("GetBucketAcl         -> grants: %d\n", len(acl.Grants))
	}

	pab, err := c.client.GetPublicAccessBlock(ctx, &s3.GetPublicAccessBlockInput{Bucket: &c.bucket})
	if err != nil {
		fmt.Printf("GetPublicAccessBlock -> error: %s\n", tail(err.Error()))
	} else if pab.PublicAccessBlockConfiguration != nil {
		fmt.Printf("GetPublicAccessBlock -> %v\n", pab.PublicAccessBlockConfiguration)
	}

	cors, err := c.client.GetBucketCors(ctx, &s3.GetBucketCorsInput{Bucket: &c.bucket})
	if err != nil {
		fmt.Printf("GetBucketCors        -> error: %s\n", tail(err.Error()))
	} else {
		fmt.Printf("GetBucketCors        -> %d rule(s)\n", len(cors.CORSRules))
		for _, r := range cors.CORSRules {
			fmt.Printf("   origins=%v methods=%v headers=%v\n", r.AllowedOrigins, r.AllowedMethods, r.AllowedHeaders)
		}
	}
}

func tail(s string) string {
	if len(s) > 220 {
		return s[len(s)-220:]
	}
	return s
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
