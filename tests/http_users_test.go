package tests

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v6"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type createUserRequest struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	LastName   string `json:"lastName"`
	FirstName  string `json:"firstName"`
	MiddleName string `json:"middleName"`
}

type updateUserRequest struct {
	Email      string `json:"email"`
	LastName   string `json:"lastName"`
	FirstName  string `json:"firstName"`
	MiddleName string `json:"middleName"`
}

type user struct {
	ID         string `json:"id"`
	Email      string `json:"email"`
	LastName   string `json:"lastName"`
	FirstName  string `json:"firstName"`
	MiddleName string `json:"middleName"`
}

type userResponse struct {
	User user `json:"user"`
}

func TestHTTPCreateUser(t *testing.T) {
	request := createUserRequest{
		Email:      gofakeit.Email(),
		Password:   gofakeit.Password(true, true, true, true, false, 12),
		LastName:   gofakeit.LastName(),
		FirstName:  gofakeit.FirstName(),
		MiddleName: gofakeit.FirstName(),
	}

	client := resty.New().
		SetBaseURL("http://localhost:8000/api/v1")

	var result userResponse

	resp, err := client.R().
		SetBody(request).
		SetResult(&result).
		Post("/users")

	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, http.StatusOK, resp.StatusCode())

	require.NotEmpty(t, result.User.ID)
	assert.Equal(t, request.Email, result.User.Email)
	assert.Equal(t, request.LastName, result.User.LastName)
	assert.Equal(t, request.FirstName, result.User.FirstName)
	assert.Equal(t, request.MiddleName, result.User.MiddleName)

	t.Logf("created user with ID %s", result.User.ID)
}

func TestHTTPUpdateUser(t *testing.T) {
	userRequest := createUserRequest{
		Email:      gofakeit.Email(),
		Password:   gofakeit.Password(true, true, true, true, false, 12),
		LastName:   gofakeit.LastName(),
		FirstName:  gofakeit.FirstName(),
		MiddleName: gofakeit.FirstName(),
	}

	client := resty.New().
		SetBaseURL("http://localhost:8000/api/v1")

	var createdUser userResponse

	resp, err := client.R().
		SetBody(userRequest).
		SetResult(&createdUser).
		Post("/users")

	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, http.StatusOK, resp.StatusCode())
	require.NotEmpty(t, createdUser.User.ID)

	t.Logf("created user with ID %s", createdUser.User.ID)

	authRequest := loginRequest{
		Email:    userRequest.Email,
		Password: userRequest.Password,
	}

	var loginResult loginResponse

	resp, err = client.R().
		SetBody(authRequest).
		SetResult(&loginResult).
		Post("/authentication/login")

	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, http.StatusOK, resp.StatusCode())
	require.NotEmpty(t, loginResult.Token)

	t.Logf("user logged in with token %s", loginResult.Token)

	request := updateUserRequest{
		Email:      gofakeit.Email(),
		LastName:   gofakeit.LastName(),
		FirstName:  gofakeit.FirstName(),
		MiddleName: gofakeit.FirstName(),
	}

	var result userResponse

	response, err := client.R().
		SetHeader("Authorization", "Bearer "+loginResult.Token.AccessToken).
		SetBody(request).
		SetResult(&result).
		Patch("/users/" + createdUser.User.ID)

	require.NoError(t, err)
	require.NotNil(t, response)
	require.Equal(t, http.StatusOK, response.StatusCode())

	assert.Equal(t, createdUser.User.ID, result.User.ID)
	assert.Equal(t, request.Email, result.User.Email)
	assert.Equal(t, request.LastName, result.User.LastName)
	assert.Equal(t, request.FirstName, result.User.FirstName)
	assert.Equal(t, request.MiddleName, result.User.MiddleName)
}

func TestHTTPGetUserMe(t *testing.T) {
	userRequest := createUserRequest{
		Email:      gofakeit.Email(),
		Password:   gofakeit.Password(true, true, true, true, false, 12),
		LastName:   gofakeit.LastName(),
		FirstName:  gofakeit.FirstName(),
		MiddleName: gofakeit.FirstName(),
	}

	client := resty.New().
		SetBaseURL("http://localhost:8000/api/v1")

	var createdUser userResponse

	resp, err := client.R().
		SetBody(userRequest).
		SetResult(&createdUser).
		Post("/users")

	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, http.StatusOK, resp.StatusCode())
	require.NotEmpty(t, createdUser.User.ID)

	t.Logf("created user with ID %s", createdUser.User.ID)

	authRequest := loginRequest{
		Email:    userRequest.Email,
		Password: userRequest.Password,
	}

	var loginResult loginResponse

	resp, err = client.R().
		SetBody(authRequest).
		SetResult(&loginResult).
		Post("/authentication/login")

	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, http.StatusOK, resp.StatusCode())
	require.NotEmpty(t, loginResult.Token)

	t.Logf("user logged in with token %s", loginResult.Token)

	var result userResponse

	resp, err = client.R().
		SetHeader("Authorization", "Bearer "+loginResult.Token.AccessToken).
		SetResult(&result).
		Get("/users/me")

	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, http.StatusOK, resp.StatusCode())

	assert.Equal(t, createdUser.User.ID, result.User.ID)
	assert.Equal(t, userRequest.Email, result.User.Email)
	assert.Equal(t, userRequest.LastName, result.User.LastName)
	assert.Equal(t, userRequest.FirstName, result.User.FirstName)
	assert.Equal(t, userRequest.MiddleName, result.User.MiddleName)
}
