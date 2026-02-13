package health

import (
	"net/http"
	"time"
)

// Checker performs HTTP health checks on agents
type Checker struct {
	Client *http.Client
}

// NewChecker creates a health checker with the given timeout
func NewChecker(timeout time.Duration) *Checker {
	return &Checker{
		Client: &http.Client{Timeout: timeout},
	}
}

// Check performs a GET request to the endpoint and returns true if status 200
func (c *Checker) Check(endpoint string) bool {
	resp, err := c.Client.Get(endpoint)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}
