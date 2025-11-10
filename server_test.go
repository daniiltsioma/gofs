package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServer(t *testing.T) {
	server := mustServer(t)

	t.Run("lists out empty root directory", func(t *testing.T) {
		// list root
		response := getResponse(server, http.MethodGet, "/")
		assertResponseBody(t, response.Body.String(), "\n")
	})

	t.Run("creates a directory on the server", func(t *testing.T) {
		// create a directory
		response := getResponse(server, http.MethodPost, "/photos/")
		assertStatus(t, response.Code, http.StatusCreated)

		// list root
		response = getResponse(server, http.MethodGet, "/")	
		assertResponseBody(t, response.Body.String(), "\nphotos/\n")
	})

	t.Run("does not create a duplicate folder", func(t *testing.T) {
		// try creating a duplicate
		response := getResponse(server, http.MethodPost, "/photos/")
		assertStatus(t, response.Code, http.StatusBadRequest)
	})

	t.Run("creates nested directories on the server", func(t *testing.T) {
		// level 2 directory
		response := getResponse(server, http.MethodPost, "/hello/world/")
		assertStatus(t, response.Code, http.StatusCreated)

		// level 3 directory
		response = getResponse(server, http.MethodPost, "/hello/world/foo/")
		assertStatus(t, response.Code, http.StatusCreated)
	})


	t.Run("creates a file on the server - w/ root slash", func(t *testing.T) {
		// create a file 
		response := getResponse(server, http.MethodPost, "/foo.txt")
		assertStatus(t, response.Code, http.StatusCreated)

	})

	t.Run("creates a file on the server - w/o root slash", func(t *testing.T) {
		// create a file 
		response := getResponse(server, http.MethodPost, "bar.txt")
		assertStatus(t, response.Code, http.StatusCreated)
	})

	t.Run("creates a nested file on the server - w/ root slash", func(t *testing.T) {
		// create a file 
		response := getResponse(server, http.MethodPost, "/hello/world/file.txt")
		assertStatus(t, response.Code, http.StatusCreated)
	})

	t.Run("creates a nested file on the server - w/o root slash", func(t *testing.T) {
		// create a file 
		response := getResponse(server, http.MethodPost, "hello/note.txt")
		assertStatus(t, response.Code, http.StatusCreated)

		// list root
		response = getResponse(server, http.MethodGet, "/")
		want := `
photos/
hello/
	world/
		foo/
		file.txt
	note.txt
foo.txt
bar.txt
`
		assertResponseBody(t, response.Body.String(), want)
	})

	t.Run("does not create a nested duplicate on server", func(t *testing.T) {
		// try creating a duplicate
		response := getResponse(server, http.MethodPost, "hello/world/file.txt")
		assertStatus(t, response.Code, http.StatusBadRequest)
	})
}

func mustServer(t *testing.T) *FileSystemServer {
	server, err := NewFileSystemServer()
	if err != nil {
		t.Fatalf("failed to start a server: %v", err)
	}
	return server
}

func getResponse(server *FileSystemServer, method string, reqUrl string) (response *httptest.ResponseRecorder) {
	request, _ := http.NewRequest(method, reqUrl, nil)
	response = httptest.NewRecorder()
	server.ServeHTTP(response, request)

	return 
}

func assertStatus(t *testing.T, got, want int) {
	t.Helper()

	if got != want {
		t.Errorf("unexpected response status, got %d want %d", got, want)
	}
}

func assertResponseBody(t *testing.T, got, want string) {
	t.Helper()

	if got != want {
		t.Errorf("unexpected response body, got %s want %s", got, want)
	}
}