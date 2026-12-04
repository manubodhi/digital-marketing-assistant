package storage

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type S3Store struct {
	endpoint      string
	bucket        string
	region        string
	accessKeyID   string
	secretKey     string
	publicBaseURL string
	httpClient    *http.Client
	nowFn         func() time.Time
}

func NewS3Store(endpoint, bucket, region, accessKeyID, secretKey, publicBaseURL string, httpClient *http.Client) *S3Store {
	if region == "" {
		region = "us-east-1"
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	return &S3Store{
		endpoint:      strings.TrimRight(strings.TrimSpace(endpoint), "/"),
		bucket:        strings.TrimSpace(bucket),
		region:        strings.TrimSpace(region),
		accessKeyID:   accessKeyID,
		secretKey:     secretKey,
		publicBaseURL: strings.TrimRight(strings.TrimSpace(publicBaseURL), "/"),
		httpClient:    httpClient,
		nowFn:         func() time.Time { return time.Now().UTC() },
	}
}

func (s *S3Store) Put(ctx context.Context, key, contentType string, data []byte) (string, error) {
	cleanKey, err := SanitizeObjectKey(key)
	if err != nil {
		return "", err
	}
	objectURL := fmt.Sprintf("%s/%s/%s", s.endpoint, s.bucket, cleanKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, objectURL, bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrStorageUploadFail, err)
	}
	req.ContentLength = int64(len(data))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if err := s.signRequest(req, data); err != nil {
		return "", fmt.Errorf("%w: %v", ErrStorageUploadFail, err)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrStorageUploadFail, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("%w: s3 PUT returned status %d", ErrStorageUploadFail, resp.StatusCode)
	}

	return s.publicBaseURL + "/" + cleanKey, nil
}

func (s *S3Store) Get(ctx context.Context, key string) ([]byte, error) {
	cleanKey, err := SanitizeObjectKey(key)
	if err != nil {
		return nil, err
	}
	objectURL := fmt.Sprintf("%s/%s/%s", s.endpoint, s.bucket, cleanKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, objectURL, nil)
	if err != nil {
		return nil, err
	}
	if err := s.signRequest(req, nil); err != nil {
		return nil, err
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrObjectNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("s3 GET returned status %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 25*1024*1024))
}

func (s *S3Store) Delete(ctx context.Context, key string) error {
	cleanKey, err := SanitizeObjectKey(key)
	if err != nil {
		return err
	}
	objectURL := fmt.Sprintf("%s/%s/%s", s.endpoint, s.bucket, cleanKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, objectURL, nil)
	if err != nil {
		return err
	}
	if err := s.signRequest(req, nil); err != nil {
		return err
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotFound {
		return fmt.Errorf("s3 DELETE returned status %d", resp.StatusCode)
	}
	return nil
}

// signRequest signs an S3 REST call using AWS Signature Version 4.
func (s *S3Store) signRequest(req *http.Request, payload []byte) error {
	parsedURL, err := url.Parse(req.URL.String())
	if err != nil {
		return err
	}
	now := s.nowFn().UTC()
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")

	sum := sha256.Sum256(payload)
	payloadHash := hex.EncodeToString(sum[:])

	host := parsedURL.Host
	req.Header.Set("Host", host)
	req.Header.Set("x-amz-date", amzDate)
	req.Header.Set("x-amz-content-sha256", payloadHash)

	canonicalHeaders := fmt.Sprintf(
		"host:%s\nx-amz-content-sha256:%s\nx-amz-date:%s\n",
		host,
		payloadHash,
		amzDate,
	)
	signedHeaders := "host;x-amz-content-sha256;x-amz-date"

	canonicalReq := strings.Join([]string{
		req.Method,
		parsedURL.EscapedPath(),
		parsedURL.RawQuery,
		canonicalHeaders,
		signedHeaders,
		payloadHash,
	}, "\n")

	reqSum := sha256.Sum256([]byte(canonicalReq))
	scope := fmt.Sprintf("%s/%s/s3/aws4_request", dateStamp, s.region)
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		scope,
		hex.EncodeToString(reqSum[:]),
	}, "\n")

	signingKey := deriveSigV4Key(s.secretKey, dateStamp, s.region, "s3")
	signature := hex.EncodeToString(hmacSHA256(signingKey, stringToSign))

	req.Header.Set(
		"Authorization",
		fmt.Sprintf(
			"AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
			s.accessKeyID,
			scope,
			signedHeaders,
			signature,
		),
	)
	return nil
}

func deriveSigV4Key(secret, dateStamp, region, service string) []byte {
	kDate := hmacSHA256([]byte("AWS4"+secret), dateStamp)
	kRegion := hmacSHA256(kDate, region)
	kService := hmacSHA256(kRegion, service)
	return hmacSHA256(kService, "aws4_request")
}

func hmacSHA256(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(data))
	return mac.Sum(nil)
}
