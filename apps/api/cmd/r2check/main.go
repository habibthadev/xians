package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"

	"xians/api/internal/storage"
)

func step(name string, err error) {
	if err != nil {
		fmt.Printf("FAIL  %s: %v\n", name, err)
		os.Exit(1)
	}
	fmt.Printf("OK    %s\n", name)
}

func main() {
	for _, p := range []string{".env", "../../.env"} {
		if _, err := os.Stat(p); err == nil {
			_ = godotenv.Load(p)
			break
		}
	}

	missing := []string{}
	for _, k := range []string{"R2_ACCOUNT_ID", "R2_ACCESS_KEY_ID", "R2_SECRET_ACCESS_KEY", "R2_BUCKET_NAME"} {
		if os.Getenv(k) == "" {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		fmt.Printf("FAIL  missing env: %v\n", missing)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	client, err := storage.NewR2Client(
		os.Getenv("R2_ACCOUNT_ID"),
		os.Getenv("R2_ACCESS_KEY_ID"),
		os.Getenv("R2_SECRET_ACCESS_KEY"),
		os.Getenv("R2_BUCKET_NAME"),
		os.Getenv("R2_PUBLIC_HOSTNAME"),
	)
	step("construct R2 client", err)

	batch := "healthcheck"
	fileID := fmt.Sprintf("r2check-%d", time.Now().UnixNano())
	ext := ".txt"
	payload := []byte("r2 healthcheck " + fileID)

	// 1. PutObject
	step("PutObject", client.PutObject(ctx, batch, fileID, ext, bytes.NewReader(payload)))

	// 2. HeadObject
	exists, err := client.HeadObject(ctx, batch, fileID, ext)
	if err != nil || !exists {
		fmt.Printf("FAIL  HeadObject: exists=%v err=%v\n", exists, err)
		os.Exit(1)
	}
	fmt.Println("OK    HeadObject")

	// 3. Presigned GET
	getURL, err := client.PresignGetURL(ctx, batch, fileID, ext)
	step("PresignGetURL", err)
	resp, err := http.Get(getURL)
	step("presigned GET request", err)
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		fmt.Printf("FAIL  presigned GET status: %d\n", resp.StatusCode)
		os.Exit(1)
	}
	if !bytes.Equal(body, payload) {
		fmt.Printf("FAIL  presigned GET body mismatch: %q\n", string(body))
		os.Exit(1)
	}
	fmt.Printf("OK    presigned GET (200, %d bytes)\n", len(body))

	// 4. Presigned PUT
	putURL, err := client.PresignPutURL(ctx, batch, fileID, ext)
	step("PresignPutURL", err)
	req, _ := http.NewRequest(http.MethodPut, putURL, bytes.NewReader([]byte("overwritten via presigned PUT")))
	putResp, err := http.DefaultClient.Do(req)
	step("presigned PUT request", err)
	putResp.Body.Close()
	if putResp.StatusCode != 200 {
		fmt.Printf("FAIL  presigned PUT status: %d\n", putResp.StatusCode)
		os.Exit(1)
	}
	fmt.Println("OK    presigned PUT (200)")

	// 5. multipart round trip
	upID, err := client.InitMultipartUpload(ctx, batch, fileID+"-mp", ext)
	step("InitMultipartUpload", err)
	partURL, err := client.PresignUploadPartURL(ctx, batch, fileID+"-mp", ext, upID, 1)
	step("PresignUploadPartURL", err)
	pReq, _ := http.NewRequest(http.MethodPut, partURL, bytes.NewReader(payload))
	pResp, err := http.DefaultClient.Do(pReq)
	step("upload part request", err)
	pResp.Body.Close()
	if pResp.StatusCode != 200 {
		fmt.Printf("FAIL  upload part status: %d\n", pResp.StatusCode)
		os.Exit(1)
	}
	etag := pResp.Header.Get("ETag")
	if etag == "" {
		fmt.Println("FAIL  upload part missing ETag")
		os.Exit(1)
	}
	fmt.Printf("OK    upload part (200, ETag %s)\n", etag)

	// 6. List + delete everything under the healthcheck prefix
	step("ListAndDeleteBatchObjects", client.ListAndDeleteBatchObjects(ctx, batch))

	// 7. confirm deletion
	exists, err = client.HeadObject(ctx, batch, fileID, ext)
	step("HeadObject after delete (err check)", err)
	if exists {
		fmt.Println("FAIL  object still present after delete")
		os.Exit(1)
	}
	fmt.Println("OK    object deleted")

	// 8. public hostname reachability (optional; R2_PUBLIC_HOSTNAME may be unset)
	host := strings.TrimSuffix(os.Getenv("R2_PUBLIC_HOSTNAME"), "/")
	if host == "" {
		fmt.Println("SKIP public hostname (R2_PUBLIC_HOSTNAME not set)")
	} else {
		hresp, err := http.Get(host)
		if err != nil {
			fmt.Printf("WARN  public hostname unreachable: %v\n", err)
		} else {
			hresp.Body.Close()
			fmt.Printf("OK    public hostname reachable (%s)\n", hresp.Status)
		}
	}

	fmt.Println("\nAll R2 checks passed.")
}
