package tunnel

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBookmarkTunnelURL(t *testing.T) {
	var gotAuth, gotMethod string
	var gotBody raindropCreateRequest

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotMethod = r.Method
		require.NoError(t, json.NewDecoder(r.Body).Decode(&gotBody))
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(raindropCreateResponse{Result: true})
	}))
	defer server.Close()

	restore := raindropAPIBase
	raindropAPIBase = server.URL
	defer func() { raindropAPIBase = restore }()

	log := zerolog.Nop()
	err := bookmarkTunnelURL("test-token", 42, "https://example.trycloudflare.com", &log)
	require.NoError(t, err)

	assert.Equal(t, "Bearer test-token", gotAuth)
	assert.Equal(t, http.MethodPost, gotMethod)
	assert.Equal(t, "https://example.trycloudflare.com", gotBody.Link)
	require.NotNil(t, gotBody.Collection)
	assert.Equal(t, 42, gotBody.Collection.ID)
}

func TestBookmarkTunnelURLNoCollection(t *testing.T) {
	var gotBody raindropCreateRequest

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, json.NewDecoder(r.Body).Decode(&gotBody))
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(raindropCreateResponse{Result: true})
	}))
	defer server.Close()

	restore := raindropAPIBase
	raindropAPIBase = server.URL
	defer func() { raindropAPIBase = restore }()

	log := zerolog.Nop()
	err := bookmarkTunnelURL("test-token", 0, "https://example.trycloudflare.com", &log)
	require.NoError(t, err)
	assert.Nil(t, gotBody.Collection)
}

func TestBookmarkTunnelURLErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	restore := raindropAPIBase
	raindropAPIBase = server.URL
	defer func() { raindropAPIBase = restore }()

	log := zerolog.Nop()
	err := bookmarkTunnelURL("bad-token", 0, "https://example.trycloudflare.com", &log)
	assert.Error(t, err)
}
