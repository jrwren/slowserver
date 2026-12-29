package main

import (
	"net/http"
	"slices"
	"testing"
)

func TestAddHeader(t *testing.T) {
	headers := make(http.Header)
	for _, arg := range []string{"X-Example: one", "x-example:\ttwo:three ", "X-Empty:"} {
		if err := addHeader(headers, arg); err != nil {
			t.Fatal(err)
		}
	}
	if got := headers.Values("X-Example"); !slices.Equal(got, []string{"one", "two:three"}) {
		t.Errorf("X-Example = %q", got)
	}
	if got := headers.Values("X-Empty"); !slices.Equal(got, []string{""}) {
		t.Errorf("X-Empty = %q", got)
	}
}

func TestAddHeaderInvalid(t *testing.T) {
	headers := make(http.Header)
	for _, arg := range []string{"missing colon", ": value", "bad name: value", "X-Test: one\r\ntwo", "X-Test: \x00"} {
		if err := addHeader(headers, arg); err == nil {
			t.Errorf("accepted invalid header %q", arg)
		}
	}
	if len(headers) != 0 {
		t.Errorf("invalid headers were stored: %v", headers)
	}
}

func TestXNWSConfig(t *testing.T) {
	headers := make(http.Header)
	headers.Add("X-Example", "test")
	for _, origin := range []string{"", "https://example.org"} {
		want := "https://example.com/echo"
		if origin != "" {
			headers.Set("Origin", origin)
			want = origin
		}
		config, err := newXNWSConfig("wss://example.com/echo", headers)
		if err != nil {
			t.Fatal(err)
		}
		if config.Origin.String() != want || config.Header.Get("Origin") != "" {
			t.Errorf("expected a single origin %q, got %v with headers %v", want, config.Origin, config.Header)
		}
		if got := config.Header.Get("X-Example"); got != "test" {
			t.Errorf("X-Example = %q", got)
		}
	}
}
