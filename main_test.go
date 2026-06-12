package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, v, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, min(len(cafeList["moscow"]), 100)},
	}

	handler := http.HandlerFunc(mainHandle)

	for _, r := range requests {
		city := "moscow"

		res := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/cafe?city=%s&count=%d", city, r.count), nil)
		handler.ServeHTTP(res, req)

		require.Equal(t, http.StatusOK, res.Code)

		var body []string
		bodyStr := strings.TrimSpace(res.Body.String())
		if bodyStr != "" {
			body = strings.Split(bodyStr, ",")
		}

		assert.Len(t, body, r.want)
	}
}

func TestCafeSearch(t *testing.T) {
	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	handler := http.HandlerFunc(mainHandle)

	for _, r := range requests {
		res := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/cafe?city=moscow&search=%s", r.search), nil)
		handler.ServeHTTP(res, req)

		require.Equal(t, http.StatusOK, res.Code)

		var body []string
		bodyStr := strings.TrimSpace(res.Body.String())
		if bodyStr != "" {
			body = strings.Split(bodyStr, ",")
		}

		require.Equal(t, r.wantCount, len(body))

		var match []string
		for _, c := range body {
			if strings.Contains(strings.ToLower(c), strings.ToLower(r.search)) {
				match = append(match, c)
			}
		}

		assert.Len(t, match, r.wantCount)
	}
}
