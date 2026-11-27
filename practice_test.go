package examples

import (
	"net/http"
	"testing"
)

func TestExample(t *testing.T) {
	actual := 2 * 3
	expected := 4

	t.Logf("Actual: %d", actual)
	t.Logf("Expected: %d", expected)

	if actual != expected {
		t.Errorf("Expected %d but got %d", expected, actual)
	}

	if actual > 10 {
		t.Fatalf("Ты че там написал? Это слишком большое число!")
	}
}

func TestCreateUser(t *testing.T) {
	resp, err := sendRequest()

	requireNotFound(t, err)
	t.Log(resp.StatusCode)
}

func sendRequest() (*http.Response, error) {
	return http.Get("https://google.com")
}

func requireNotFound(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
