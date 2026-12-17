// Package api is a minimal client for the M-Ultimate REST API
// (contracts/openapi/multimate.v1.yaml). Standard library only.
package api

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Error is the API error body, carrying a stable MU-* code.
type Error struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %s (HTTP %d)", e.Code, e.Message, e.Status) }

// Client talks to one server with an optional bearer token.
type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

// New returns a client with sane timeouts.
func New(baseURL, token string) *Client {
	return &Client{BaseURL: baseURL, Token: token, HTTP: &http.Client{Timeout: 30 * time.Second}}
}

// Do sends a request and decodes a JSON response into out (if non-nil).
// State-changing methods get a fresh Idempotency-Key.
func (c *Client) Do(method, path string, query url.Values, body, out any) error {
	u := c.BaseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, u, rd)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	if method != http.MethodGet {
		req.Header.Set("Idempotency-Key", newKey())
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		e := &Error{Status: resp.StatusCode}
		if json.Unmarshal(data, e) != nil || e.Code == "" {
			e.Code, e.Message = "MU-GEN-005", string(data)
		}
		return e
	}
	if out != nil && len(data) > 0 {
		return json.Unmarshal(data, out)
	}
	return nil
}

func newKey() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Asset mirrors components.schemas.Asset.
type Asset struct {
	ID          string            `json:"id"`
	Kind        string            `json:"kind"`
	Name        string            `json:"name"`
	Hostname    *string           `json:"hostname"`
	Criticality int               `json:"criticality"`
	Lifecycle   string            `json:"lifecycle"`
	Source      string            `json:"source"`
	Attributes  map[string]string `json:"attributes"`
	LastSeen    string            `json:"last_seen"`
}

// Agent mirrors components.schemas.Agent.
type Agent struct {
	ID            string  `json:"id"`
	Kind          string  `json:"kind"`
	AssetID       string  `json:"asset_id"`
	Version       *string `json:"version"`
	Status        string  `json:"status"`
	LastHeartbeat *string `json:"last_heartbeat"`
	CertNotAfter  string  `json:"cert_not_after"`
}

// AuditEntry mirrors components.schemas.AuditEntry.
type AuditEntry struct {
	Seq     int64          `json:"seq"`
	TS      string         `json:"ts"`
	Actor   string         `json:"actor"`
	Action  string         `json:"action"`
	Target  *string        `json:"target"`
	Outcome string         `json:"outcome"`
	Details map[string]any `json:"details"`
	Hash    string         `json:"hash"`
}

// Page is a cursor-paginated list.
type Page[T any] struct {
	Items      []T     `json:"items"`
	NextCursor *string `json:"next_cursor"`
}
