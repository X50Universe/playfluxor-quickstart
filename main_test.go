package main

import (
	"strings"
	"testing"

	"github.com/valyala/fasthttp"
)

func TestPingHandler(t *testing.T) {
	pool = newWorkerPool(4, 64)
	defer pool.Stop()

	ctx := &fasthttp.RequestCtx{}
	ctx.Request.SetRequestURI("/ping")
	handlePing(ctx)

	body := string(ctx.Response.Body())
	if body != "pong" {
		t.Errorf("expected 'pong', got %q", body)
	}
}

func TestDashboardHandler(t *testing.T) {
	ctx := &fasthttp.RequestCtx{}
	ctx.Request.SetRequestURI("/dashboard")
	handleDashboard(ctx)

	ct := string(ctx.Response.Header.ContentType())
	if !strings.Contains(ct, "text/html") {
		t.Errorf("expected html content type, got %q", ct)
	}
	body := string(ctx.Response.Body())
	if !strings.Contains(body, "PlayFluxor") {
		t.Errorf("dashboard response missing expected content")
	}
}

func TestNotFoundHandler(t *testing.T) {
	ctx := &fasthttp.RequestCtx{}
	ctx.Request.SetRequestURI("/unknown")
	requestHandler(ctx)

	if ctx.Response.StatusCode() != fasthttp.StatusNotFound {
		t.Errorf("expected 404, got %d", ctx.Response.StatusCode())
	}
}
