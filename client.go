package main

import (
	"fmt"
	"net/http"

	garage "git.deuxfleurs.fr/garage-sdk/garage-admin-sdk-golang"
)

type GarageClient struct {
	Client *garage.APIClient
}

func NewGarageClient(scheme, host, token string) (*GarageClient, error) {
	cfg := garage.NewConfiguration()
	cfg.Scheme = scheme
	cfg.Host = host
	cfg.DefaultHeader["Authorization"] = fmt.Sprintf("Bearer %s", token)

	client := garage.NewAPIClient(cfg)

	return &GarageClient{Client: client}, nil
}

// deleteError closes a delete response. Something that is already gone is not an error.
func deleteError(resp *http.Response, err error) error {
	if resp == nil {
		return err
	}

	if resp.Body != nil {
		defer func() { _ = resp.Body.Close() }()
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil
	}

	return err
}

// closeBody closes a response body, if there is one.
func closeBody(resp *http.Response) {
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
}
