package registrar

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// DNSRegistrar handles agent registration with the Agenium DNS server
type DNSRegistrar struct {
	DNSURL string
	Client *http.Client
}

// NewDNSRegistrar creates a new registrar
func NewDNSRegistrar(dnsURL string) *DNSRegistrar {
	return &DNSRegistrar{
		DNSURL: dnsURL,
		Client: &http.Client{Timeout: 10 * time.Second},
	}
}

type registerPayload struct {
	Name         string   `json:"name"`
	Domain       string   `json:"domain"`
	Endpoint     string   `json:"endpoint"`
	APIKey       string   `json:"api_key"`
	Capabilities []string `json:"capabilities,omitempty"`
}

type deregisterPayload struct {
	Domain string `json:"domain"`
	APIKey string `json:"api_key"`
}

type heartbeatPayload struct {
	Domain string `json:"domain"`
	APIKey string `json:"api_key"`
	Status string `json:"status"`
}

// Register registers an agent with the DNS server
func (r *DNSRegistrar) Register(name, domain, endpoint, apiKey string, capabilities []string) error {
	payload := registerPayload{
		Name:         name,
		Domain:       domain,
		Endpoint:     endpoint,
		APIKey:       apiKey,
		Capabilities: capabilities,
	}
	return r.post("/api/agents/register", payload)
}

// Deregister removes an agent from the DNS server
func (r *DNSRegistrar) Deregister(domain, apiKey string) error {
	payload := deregisterPayload{Domain: domain, APIKey: apiKey}
	return r.post("/api/agents/deregister", payload)
}

// Heartbeat sends a health heartbeat
func (r *DNSRegistrar) Heartbeat(domain, apiKey string) error {
	payload := heartbeatPayload{Domain: domain, APIKey: apiKey, Status: "healthy"}
	return r.post("/api/agents/heartbeat", payload)
}

func (r *DNSRegistrar) post(path string, payload interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal error: %w", err)
	}

	resp, err := r.Client.Post(r.DNSURL+path, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("request error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("DNS server returned %d", resp.StatusCode)
	}
	return nil
}
