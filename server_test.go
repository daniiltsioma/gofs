package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServer(t *testing.T) {

	t.Run("lists out empty root directory", func(t *testing.T) {
		server, err := NewFileSystemServer()
		if err != nil {
			t.Fatalf("failed to init server: %v", err)
		}
		request, _ := http.NewRequest(http.MethodGet, "/", nil)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		got := response.Body.String()
		want := "\n"
		if got != want {
			t.Errorf("got %q want %q", got, want)
		}
	})

	t.Run("creates a directory on the server", func(t *testing.T) {
		server, err := NewFileSystemServer()
		if err != nil {
			t.Fatalf("failed to init server: %v", err)
		}
		
		// create a directory
		request, _ := http.NewRequest(http.MethodPost, "/photos/", nil)
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		status := response.Result().StatusCode
		if status != 201 {
			t.Fatalf("unexpected response status, expected %d got %d", 201, status)
		}

		// list root
		request, _ = http.NewRequest(http.MethodGet, "/", nil)
		response = httptest.NewRecorder()
		server.ServeHTTP(response, request)

		got := response.Body.String()
		want := "\nphotos/\n"
		if got != want {
			t.Errorf("got %q want %q", got, want)
		}
	})

	t.Run("creates a nested directory on the server", func(t *testing.T) {
		server, err := NewFileSystemServer()
		if err != nil {
			t.Fatalf("failed to init server: %v", err)
		}

		// level 1 directory
		request, _ := http.NewRequest(http.MethodPost, "/hello/", nil)
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		status := response.Result().StatusCode
		if status != 201 {
			t.Fatalf("unexpected response status, expected %d got %d: %s", 201, status, response.Body)
		}

		// level 2 directory
		request, _ = http.NewRequest(http.MethodPost, "/hello/world/", nil)
		response = httptest.NewRecorder()
		server.ServeHTTP(response, request)
		status = response.Result().StatusCode
		if status != 201 {
			t.Fatalf("unexpected response status, expected %d got %d: %s", 201, status, response.Body)
		}

		// level 3 directory
		request, _ = http.NewRequest(http.MethodPost, "/hello/world/foo/", nil)
		response = httptest.NewRecorder()
		server.ServeHTTP(response, request)
		status = response.Result().StatusCode
		if status != 201 {
			t.Fatalf("unexpected response status, expected %d got %d: %s", 201, status, response.Body)
		}

		// list root
		request, _ = http.NewRequest(http.MethodGet, "/", nil)
		response = httptest.NewRecorder()
		server.ServeHTTP(response, request)

		got := response.Body.String()
		want := `
hello/
	world/
		foo/
`
		if got != want {
			t.Errorf("got %q want %q", got, want)
		}
	})

	t.Run("does not create a duplicate folder", func(t *testing.T) {
		server, err := NewFileSystemServer()
		if err != nil {
			t.Fatalf("failed to init server: %v", err)
		}

		// level 1 directory
		request, _ := http.NewRequest(http.MethodPost, "/hello/", nil)
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		status := response.Result().StatusCode
		if status != 201 {
			t.Fatalf("unexpected response status, expected %d got %d: %s", 201, status, response.Body)
		}

		// try creating a duplicate
		request, _ = http.NewRequest(http.MethodPost, "/hello/", nil)
		response = httptest.NewRecorder()
		server.ServeHTTP(response, request)
		status = response.Result().StatusCode
		if status != http.StatusBadRequest {
			t.Fatalf("unexpected response status, expected %d got %d", http.StatusBadRequest, status)
		}
	})

	t.Run("creates a file on the server - w/ root slash", func(t *testing.T) {
		server, err := NewFileSystemServer()
		if err != nil {
			t.Fatalf("failed to init server: %v", err)
		}

		// create a file 
		request, _ := http.NewRequest(http.MethodPost, "/foo.txt", nil)
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		status := response.Result().StatusCode
		if status != 201 {
			t.Fatalf("unexpected response status, expected %d got %d: %s", 201, status, response.Body)
		}

		// list root
		request, _ = http.NewRequest(http.MethodGet, "/", nil)
		response = httptest.NewRecorder()
		server.ServeHTTP(response, request)

		got := response.Body.String()
		want := `
foo.txt
`
		if got != want {
			t.Errorf("got %q want %q", got, want)
		}
	})

	t.Run("creates a file on the server - w/o root slash", func(t *testing.T) {
		server, err := NewFileSystemServer()
		if err != nil {
			t.Fatalf("failed to init server: %v", err)
		}

		// create a file 
		request, _ := http.NewRequest(http.MethodPost, "foo.txt", nil)
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		status := response.Result().StatusCode
		if status != 201 {
			t.Fatalf("unexpected response status, expected %d got %d: %s", 201, status, response.Body)
		}

		// list root
		request, _ = http.NewRequest(http.MethodGet, "/", nil)
		response = httptest.NewRecorder()
		server.ServeHTTP(response, request)

		got := response.Body.String()
		want := `
foo.txt
`
		if got != want {
			t.Errorf("got %q want %q", got, want)
		}
	})

	t.Run("creates a nested file on the server - w/ root slash", func(t *testing.T) {
		server, err := NewFileSystemServer()
		if err != nil {
			t.Fatalf("failed to init server: %v", err)
		}

		// create a file 
		request, _ := http.NewRequest(http.MethodPost, "/hello/world/foo.txt", nil)
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		status := response.Result().StatusCode
		if status != 201 {
			t.Fatalf("unexpected response status, expected %d got %d: %s", 201, status, response.Body)
		}

		// list root
		request, _ = http.NewRequest(http.MethodGet, "/", nil)
		response = httptest.NewRecorder()
		server.ServeHTTP(response, request)

		got := response.Body.String()
		want := `
hello/
	world/
		foo.txt
`
		if got != want {
			t.Errorf("got %s want %s", got, want)
		}
	})

	t.Run("creates a nested file on the server - w/o root slash", func(t *testing.T) {
		server, err := NewFileSystemServer()
		if err != nil {
			t.Fatalf("failed to init server: %v", err)
		}

		// create a file 
		request, _ := http.NewRequest(http.MethodPost, "hello/world/foo.txt", nil)
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		status := response.Result().StatusCode
		if status != 201 {
			t.Fatalf("unexpected response status, expected %d got %d: %s", 201, status, response.Body)
		}

		// list root
		request, _ = http.NewRequest(http.MethodGet, "/", nil)
		response = httptest.NewRecorder()
		server.ServeHTTP(response, request)

		got := response.Body.String()
		want := `
hello/
	world/
		foo.txt
`
		if got != want {
			t.Errorf("got %s want %s", got, want)
		}
	})

	t.Run("does not create a nested duplicate on server", func(t *testing.T) {
		server, err := NewFileSystemServer()
		if err != nil {
			t.Fatalf("failed to init server: %v", err)
		}

		// create a file 
		request, _ := http.NewRequest(http.MethodPost, "hello/world/foo.txt", nil)
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		status := response.Result().StatusCode
		if status != 201 {
			t.Fatalf("unexpected response status, expected %d got %d: %s", 201, status, response.Body)
		}

		// try creating a duplicate
		request, _ = http.NewRequest(http.MethodPost, "hello/world/foo.txt", nil)
		response = httptest.NewRecorder()
		server.ServeHTTP(response, request)
		status = response.Result().StatusCode
		if status != 400 {
			t.Fatalf("unexpected response status, expected %d got %d", 400, status)
		}
	})

}