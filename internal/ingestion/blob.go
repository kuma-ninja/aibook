package ingestion

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
)

// BlobUploader stores raw PDFs in Azure Blob Storage and returns the URL.
type BlobUploader struct {
	client     *azblob.Client
	container  string
	serviceURL string
}

// NewBlobUploader builds a blob uploader from an Azure Storage connection string.
// Container is the blob container name (e.g. "books-pdfs"). It is NOT created here;
// provision it via Bicep or Azure portal.
func NewBlobUploader(connectionString, container string) (*BlobUploader, error) {
	if connectionString == "" {
		return nil, fmt.Errorf("connection string is empty")
	}
	if container == "" {
		return nil, fmt.Errorf("container is empty")
	}
	client, err := azblob.NewClientFromConnectionString(connectionString, nil)
	if err != nil {
		return nil, fmt.Errorf("build blob client: %w", err)
	}
	return &BlobUploader{
		client:     client,
		container:  container,
		serviceURL: parseServiceURL(connectionString),
	}, nil
}

// Upload streams the given reader into <container>/<blobName> and returns the blob URL.
func (b *BlobUploader) Upload(ctx context.Context, blobName string, body io.Reader) (string, error) {
	if _, err := b.client.UploadStream(ctx, b.container, blobName, body, nil); err != nil {
		return "", fmt.Errorf("upload blob %q: %w", blobName, err)
	}
	// The blob is stored under the raw name (the SDK handles that), but the
	// returned URL must be percent-encoded so spaces and other special chars
	// produce a valid, fetchable URL. Escape each path segment so '/' in a
	// virtual-directory name stays a separator.
	return fmt.Sprintf("%s/%s/%s", b.serviceURL, b.container, escapeBlobPath(blobName)), nil
}

// escapeBlobPath percent-encodes a blob name for use in a URL, escaping each
// '/'-separated segment individually so virtual-directory separators survive.
func escapeBlobPath(blobName string) string {
	segments := strings.Split(blobName, "/")
	for i, s := range segments {
		segments[i] = url.PathEscape(s)
	}
	return strings.Join(segments, "/")
}

// parseServiceURL extracts the blob service base URL from a connection string.
// Handles both Azure and Azurite (BlobEndpoint=) formats.
func parseServiceURL(connStr string) string {
	values := map[string]string{}
	for _, part := range strings.Split(connStr, ";") {
		if kv := strings.SplitN(part, "=", 2); len(kv) == 2 {
			values[kv[0]] = kv[1]
		}
	}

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
