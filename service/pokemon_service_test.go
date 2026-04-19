package service_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/vmachadoss/poke-client/client"
	"github.com/vmachadoss/poke-client/service"
)

func newMockServer(t *testing.T, statusCode int, body any) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(body)
	}))
}

func TestGetPokemon_Success(t *testing.T) {
	fakePokemon := map[string]any{
		"id":      25,
		"name":    "pikachu",
		"height":  4,
		"weight":  60,
		"types":   []any{},
		"stats":   []any{},
		"sprites": map[string]any{"front_default": "url"},
	}
	server := newMockServer(t, http.StatusOK, fakePokemon)
	defer server.Close()

	c := client.New(server.URL, 5*time.Second)
	svc := service.NewPokemonService(c)
	ctx := context.Background()
	p, err := svc.GetPokemon(ctx, "pikachu")

	if err != nil {
		t.Fatalf("expect nil, got %v", err)
	}
	if p.Name != "pikachu" {
		t.Fatalf("expect pikachu, got %s", p.Name)
	}
}

func TestGetPokemon_NotFound(t *testing.T) {
	server := newMockServer(t, http.StatusNotFound, nil)
	defer server.Close()

	c := client.New(server.URL, 5*time.Second)
	svc := service.NewPokemonService(c)
	ctx := context.Background()
	_, err := svc.GetPokemon(ctx, "fakemon")

	if err == nil {
		t.Fatalf("expect error, got nil")
	}
}

func TestGetPokemon_ContextCanceled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	c := client.New(server.URL, 10*time.Second)
	svc := service.NewPokemonService(c)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := svc.GetPokemon(ctx, "slowpoke")

	if err == nil {
		t.Fatal("esperava erro de timeout, got nil")
	}

	if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Errorf("esperava DeadlineExceeded, got %v", ctx.Err())
	}
}
