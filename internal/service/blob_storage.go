package service

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
)

// AzureBlobStorage implements BlobStorage using Azure Blob Storage
type AzureBlobStorage struct {
	client     *azblob.Client
	container  string
	serviceURL string
}

// NewAzureBlobStorage creates a new Azure Blob Storage client from a connection string
func NewAzureBlobStorage(connectionString, container string) (*AzureBlobStorage, error) {
	client, err := azblob.NewClientFromConnectionString(connectionString, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create blob client: %w", err)
	}
	return &AzureBlobStorage{
		client:     client,
		container:  container,
		serviceURL: parseServiceURL(connectionString),
	}, nil
}

// Upload stores a file in blob storage and returns its URL
func (b *AzureBlobStorage) Upload(ctx context.Context, blobName string, reader io.Reader) (string, error) {
	_, err := b.client.UploadStream(ctx, b.container, blobName, reader, nil)
	if err != nil {
		return "", fmt.Errorf("failed to upload blob %s: %w", blobName, err)
	}
	blobURL := fmt.Sprintf("%s/%s/%s", b.serviceURL, b.container, blobName)
	return blobURL, nil
}

// parseServiceURL extracts the blob service base URL from a connection string.
// Handles both real Azure and Azurite (local emulator) connection strings.
func parseServiceURL(connStr string) string {
	values := map[string]string{}
	for _, part := range strings.Split(connStr, ";") {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 {
			values[kv[0]] = kv[1]
		}
	}

	// Azurite or custom endpoint
	if ep, ok := values["BlobEndpoint"]; ok {
		return strings.TrimRight(ep, "/")
	}

	protocol := "https"
	if p, ok := values["DefaultEndpointsProtocol"]; ok {
		protocol = p
	}
	suffix := "core.windows.net"
	if s, ok := values["EndpointSuffix"]; ok {
		suffix = s
	}
	return fmt.Sprintf("%s://%s.blob.%s", protocol, values["AccountName"], suffix)
}
