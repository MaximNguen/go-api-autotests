package examples

import (
	"testing"
)

func TestUservalidation(t *testing.T) {
	t.Run("valid email", func(t *testing.T) {
		email := "gugugaga"

		if email == "" {
			t.Fatal("empty email bruh")
		}
	})

	t.Run("empty email", func(t *testing.T) {
		email := ""

		if email != "" {
			t.Fatal("not empty email bruh")
		}
	})
}

func TestStatusCode(t *testing.T) {
	testCases := []struct {
		name     string
		actual   int
		expected int
	}{
		{
			name:     "create",
			actual:   201,
			expected: 201,
		},
		{
			name:     "get",
			actual:   200,
			expected: 200,
		},
		{
			name:     "delete",
			actual:   204,
			expected: 204,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if testCase.actual != testCase.expected {
				t.Fatalf("Expected %d but got %d", testCase.expected, testCase.actual)
			}
		})
	}
}
