package main

import (
	"net/http/httptest"
	"testing"
)

func TestTenantRequired(t *testing.T) {
	s := &Server{}
	req := httptest.NewRequest("GET", "/api/v1/tasks", nil)
	if _, err := s.tenant(req); err == nil {
		t.Fatal("expected missing tenant header to be rejected")
	}
	req.Header.Set("X-Tenant-ID", "org-1")
	got, err := s.tenant(req)
	if err != nil || got != "org-1" {
		t.Fatalf("expected org-1, got %q, err=%v", got, err)
	}
}
