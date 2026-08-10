package tunnel

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

const (
	// RaindropTokenFlag supplies a Raindrop.io API token (see
	// https://developer.raindrop.io/v1/authentication/token) used to
	// bookmark quick Tunnel URLs so they sync to the user's other devices.
	RaindropTokenFlag = "raindrop-token"
	// RaindropCollectionFlag optionally selects which Raindrop.io
	// collection the bookmark is saved into.
	RaindropCollectionFlag = "raindrop-collection"

	raindropHTTPTimeout = 15 * time.Second
)

// raindropAPIBase is a var (not const) so tests can point it at a fake server.
var raindropAPIBase = "https://api.raindrop.io/rest/v1"

type raindropCreateRequest struct {
	Link       string                 `json:"link"`
	Title      string                 `json:"title"`
	Collection *raindropCollectionRef `json:"collection,omitempty"`
}

type raindropCollectionRef struct {
	ID int `json:"$id"`
}

type raindropCreateResponse struct {
	Result bool `json:"result"`
}

// bookmarkTunnelURL saves tunnelURL as a Raindrop.io bookmark using token
// auth (Authorization: Bearer <token>), so it becomes reachable from the
// Raindrop apps on the user's other devices (e.g. mobile).
func bookmarkTunnelURL(token string, collectionID int, tunnelURL string, log *zerolog.Logger) error {
	reqBody := raindropCreateRequest{
		Link:  tunnelURL,
		Title: fmt.Sprintf("cloudflared tunnel: %s", tunnelURL),
	}
	if collectionID != 0 {
		reqBody.Collection = &raindropCollectionRef{ID: collectionID}
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return errors.Wrap(err, "failed to build Raindrop.io bookmark request")
	}

	client := http.Client{Timeout: raindropHTTPTimeout}
	req, err := http.NewRequest(http.MethodPost, raindropAPIBase+"/raindrop", bytes.NewReader(body))
	if err != nil {
		return errors.Wrap(err, "failed to build Raindrop.io bookmark request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := client.Do(req)
	if err != nil {
		return errors.Wrap(err, "failed to reach Raindrop.io")
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Raindrop.io returned unexpected status %s", resp.Status)
	}

	var data raindropCreateResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return errors.Wrap(err, "failed to parse Raindrop.io response")
	}
	if !data.Result {
		return errors.New("Raindrop.io did not confirm the bookmark was created")
	}

	log.Info().Str("url", tunnelURL).Msg("Saved tunnel URL to Raindrop.io")
	return nil
}
