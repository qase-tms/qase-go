package clients

import (
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"time"

	"github.com/qase-tms/qase-go/pkg/qase-go/domain"
	api_v1_client "github.com/qase-tms/qase-go/qase-api-client"
)

// V1Client implements Client interface using Qase API v1
type V1Client struct {
	client *api_v1_client.APIClient
	config ClientConfig
}

// NewV1Client creates a new API v1 client
func NewV1Client(config ClientConfig) (*V1Client, error) {
	cfg := api_v1_client.NewConfiguration()

	if config.BaseURL != "" {
		cfg.Servers = api_v1_client.ServerConfigurations{
			{
				URL:         versionedServerURL(config.BaseURL, "v1"),
				Description: "Custom API server",
			},
		}
	}

	// The generated v1 client would otherwise share http.DefaultClient: no retries, no timeout.
	cfg.HTTPClient = newHTTPClient()

	client := api_v1_client.NewAPIClient(cfg)

	return &V1Client{
		client: client,
		config: config,
	}, nil
}

// SendResult is not supported in API v1 client
func (c *V1Client) SendResult(ctx context.Context, projectCode string, runID int64, result *domain.TestResult) error {
	return fmt.Errorf("SendResult is not supported in API v1 client. Please use V2Client instead. You can create it with clients.NewV2Client()")
}

// SendResults is not supported in API v1 client
func (c *V1Client) SendResults(ctx context.Context, projectCode string, runID int64, results []*domain.TestResult) error {
	return fmt.Errorf("SendResults is not supported in API v1 client. Please use V2Client instead. You can create it with clients.NewV2Client()")
}

// uploadAttachmentsInternal uploads attachments and returns all hashes
// This is used internally by AttachmentUploader interface
func (c *V1Client) uploadAttachmentsInternal(ctx context.Context, projectCode string, file []*os.File) ([]string, error) {
	if len(file) == 0 {
		return nil, fmt.Errorf("no files provided")
	}

	// Set API token in context
	authCtx := context.WithValue(ctx, api_v1_client.ContextAPIKeys, map[string]api_v1_client.APIKey{
		"TokenAuth": {
			Key: c.config.APIToken,
		},
	})

	resp, r, err := c.client.AttachmentsAPI.
		UploadAttachment(authCtx, projectCode).
		File(file).
		Execute()

	if err != nil {
		return nil, NewQaseApiError(err.Error(), extractBody(r))
	}

	if len(resp.Result) == 0 {
		return nil, fmt.Errorf("no attachment hash returned from API")
	}

	// Extract all hashes from the response
	hashes := make([]string, 0, len(resp.Result))
	for _, result := range resp.Result {
		if result.Hash != nil {
			hashes = append(hashes, *result.Hash)
		}
	}

	if len(hashes) == 0 {
		return nil, fmt.Errorf("no valid attachment hash returned from API")
	}

	return hashes, nil
}

// UploadAttachment uploads attachments to Qase API v1
// Implements Client interface - returns only the first hash for backward compatibility
func (c *V1Client) UploadAttachment(ctx context.Context, projectCode string, file []*os.File) (string, error) {
	hashes, err := c.uploadAttachmentsInternal(ctx, projectCode, file)
	if err != nil {
		return "", err
	}
	return hashes[0], nil
}

// CreateRun creates an automated test run and returns its ID. Results sent to
// the run must not start before startTime.
func (c *V1Client) CreateRun(ctx context.Context, projectCode, title, description string, startTime time.Time) (int64, error) {
	run := api_v1_client.NewRunCreate(title)
	run.SetIsAutotest(true)
	run.SetStartTime(startTime.UTC().Format("2006-01-02 15:04:05"))
	if description != "" {
		run.SetDescription(description)
	}

	resp, r, err := c.client.RunsAPI.CreateRun(c.authContext(ctx), projectCode).RunCreate(*run).Execute()
	if err != nil {
		return 0, NewQaseApiError(err.Error(), extractBody(r))
	}
	result, ok := resp.GetResultOk()
	if !ok || result.GetId() == 0 {
		return 0, fmt.Errorf("no run ID returned from API")
	}
	return result.GetId(), nil
}

// CompleteRun marks a test run as completed
func (c *V1Client) CompleteRun(ctx context.Context, projectCode string, runID int64) error {
	if runID <= 0 || runID > math.MaxInt32 {
		return fmt.Errorf("run ID %d is out of range", runID)
	}
	_, r, err := c.client.RunsAPI.CompleteRun(c.authContext(ctx), projectCode, int32(runID)).Execute()
	if err != nil {
		return NewQaseApiError(err.Error(), extractBody(r))
	}
	return nil
}

func (c *V1Client) authContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, api_v1_client.ContextAPIKeys, map[string]api_v1_client.APIKey{
		"TokenAuth": {Key: c.config.APIToken},
	})
}

// NewQaseApiError creates a new Qase API error
func NewQaseApiError(message string, body []byte) error {
	if len(body) > 0 {
		return fmt.Errorf("qase API error: %s, response body: %s", message, string(body))
	}
	return fmt.Errorf("qase API error: %s", message)
}

// extractBody extracts the response body for error reporting
func extractBody(resp *http.Response) []byte {
	if resp == nil || resp.Body == nil {
		return nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}

	return body
}

// GetClient returns the underlying API v1 client
func (c *V1Client) GetAPIClient() *api_v1_client.APIClient {
	return c.client
}
