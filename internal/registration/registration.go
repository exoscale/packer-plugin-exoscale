// Package registration registers Compute instance templates with the egoscale v3 SDK.
package registration

import (
	"context"
	"fmt"
	"net/url"
	"time"

	exoapi "github.com/exoscale/egoscale/v2/api"
	egoscalev3 "github.com/exoscale/egoscale/v3"
	exocredentials "github.com/exoscale/egoscale/v3/credentials"
)

// Endpoint returns the v3 API endpoint for the given environment and zone.
func Endpoint(environment, zone string) egoscalev3.Endpoint {
	endpoint := exoapi.NewReqEndpoint(environment, zone)
	return egoscalev3.Endpoint((&url.URL{Scheme: "https", Host: endpoint.Host(), Path: "/" + exoapi.Prefix}).String())
}

// NewClient returns a v3 client for the given environment and zone.
func NewClient(apiKey, apiSecret, environment, zone, userAgent string) (*egoscalev3.Client, error) {
	return egoscalev3.NewClient(
		exocredentials.NewStaticCredentials(apiKey, apiSecret),
		egoscalev3.ClientOptWithEndpoint(Endpoint(environment, zone)),
		egoscalev3.ClientOptWithUserAgent(userAgent),
	)
}

// Register registers a template and returns its ID once the operation has succeeded.
func Register(
	ctx context.Context,
	client *egoscalev3.Client,
	req egoscalev3.RegisterTemplateRequest,
	timeout time.Duration,
) (string, error) {
	if err := client.Validate(req); err != nil {
		return "", err
	}
	op, err := client.RegisterTemplate(ctx, req)
	if err != nil {
		return "", err
	}

	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	op, err = client.Wait(waitCtx, op)
	if err != nil {
		return "", err
	}
	if op.State != egoscalev3.OperationStateSuccess {
		return "", fmt.Errorf("operation %q ended in state %q (%s): %s", op.ID, op.State, op.Reason, op.Message)
	}
	if op.Reference == nil || op.Reference.ID == "" {
		return "", fmt.Errorf("operation %q returned no template ID", op.ID)
	}

	return op.Reference.ID.String(), nil
}
