package gcs_client

import (
	"context"
	"fmt"

	"cloud.google.com/go/storage"
	"github.com/google/uuid"
	"github.com/spf13/viper"
	"google.golang.org/api/option"

	"mime"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type GCSClient struct {
	client          *storage.Client
	bucketName      string
	signedURLExpiry time.Duration
	serviceEmail    string
}

func NewGCSClient(ctx context.Context, bucketName string) *GCSClient {
	client, err := storage.NewClient(ctx, option.WithCredentialsFile(viper.GetString("GOOGLE_APPLICATION_CREDENTIALS")))
	if err != nil {
		panic(err)
	}
	if bucketName == "" {
		panic("GCS bucket name is not provided")
	}
	if viper.GetString("GCS_SERVICE_EMAIL") == "" {
		panic("GCS service email is not provided")
	}

	signedURLExpiry := viper.GetString("GCS_SIGNED_URL_EXPIRY")
	if signedURLExpiry == "" {
		signedURLExpiry = "15m"
	}
	duration, err := time.ParseDuration(signedURLExpiry)

	return &GCSClient{client: client, bucketName: bucketName, signedURLExpiry: duration, serviceEmail: viper.GetString("GCS_SERVICE_EMAIL")}
}

func (g *GCSClient) UploadFile(ctx context.Context, data []byte, originalName string) (*string, *string, error) {
	id := uuid.New().String()
	ext := filepath.Ext(originalName)
	objectName := fmt.Sprintf("%s", id)

	bucket := g.client.Bucket(g.bucketName)
	object := bucket.Object(objectName)
	writer := object.NewWriter(ctx)

	mimeType := mime.TypeByExtension(ext)
	writer.ContentType = mimeType

	if _, err := writer.Write(data); err != nil {
		writer.Close()
		return nil, nil, err
	}

	if err := writer.Close(); err != nil {
		fmt.Println("Failed to close writer:", err)
		return nil, nil, err
	}

	attrs, err := object.Attrs(ctx)
	if err != nil {
		return nil, nil, err
	}

	return &attrs.Name, &attrs.ContentType, nil
}

func (g *GCSClient) DownloadFile(ctx context.Context, objectName string) ([]byte, error) {
	bucket := g.client.Bucket(g.bucketName)
	object := bucket.Object(objectName)
	reader, err := object.NewReader(ctx)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	data := make([]byte, reader.Attrs.Size)
	_, err = reader.Read(data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (g *GCSClient) GenerateSignedURL(objectName string, mimeType string) (string, error) {
	// fake-gcs-server serves object media unsigned and rejects nothing on the
	// signature; V4 signing needs a real SA key the emulator doesn't have.
	if host := os.Getenv("STORAGE_EMULATOR_HOST"); host != "" {
		return fmt.Sprintf("%s/%s/%s", strings.TrimRight(host, "/"), g.bucketName, objectName), nil
	}

	opts := &storage.SignedURLOptions{
		Scheme:         storage.SigningSchemeV4,
		Method:         "GET",
		Expires:        time.Now().Add(g.signedURLExpiry),
		GoogleAccessID: g.serviceEmail,
		QueryParameters: url.Values{
			"response-content-type":        []string{mimeType},
			"response-content-disposition": []string{"inline"},
		},
	}

	resURL, err := g.client.Bucket(g.bucketName).SignedURL(objectName, opts)
	if err != nil {
		return "", fmt.Errorf("failed to generate signed URL: %w", err)
	}

	return resURL, nil
}

func (g *GCSClient) DeleteFile(ctx context.Context, objectName string) error {
	bucket := g.client.Bucket(g.bucketName)
	object := bucket.Object(objectName)
	return object.Delete(ctx)
}
