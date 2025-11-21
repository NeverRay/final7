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
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	//взял Тулу так как точно упоминается в тестах
	city := "tula"
	totalCafe := len(cafeList[city])

	tests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: min(totalCafe, 100)},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprintf("count=%d", tc.count), func(t *testing.T) {
			url := fmt.Sprintf("/cafe?city=%s&count=%d", city, tc.count)
			response := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, url, nil)
			handler.ServeHTTP(response, req)

			require.Equal(t, http.StatusOK, response.Code)

			body := strings.TrimSpace(response.Body.String())
			var got int
			if body == "" {
				got = 0
			} else {
				got = len(strings.Split(body, ","))
			}

			assert.Equal(t, tc.want, got,
				"expected %d cafes for count=%d, got %d (response: %q)",
				tc.want, tc.count, got, body)
		})
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, tc := range requests {
		t.Run("search="+tc.search, func(t *testing.T) {
			url := "/cafe?city=moscow&search=" + tc.search
			response := httptest.NewRecorder()
			req := httptest.NewRequest("GET", url, nil)
			handler.ServeHTTP(response, req)

			require.Equal(t, http.StatusOK, response.Code)

			body := strings.TrimSpace(response.Body.String())
			var cafes []string
			if body != "" {
				cafes = strings.Split(body, ",")
			} else {
				cafes = []string{}
			}

			assert.Equal(t, tc.wantCount, len(cafes),
				"search=%q: expected %d cafes, got %d (response: %q)",
				tc.search, tc.wantCount, len(cafes), body)

			searchLower := strings.ToLower(tc.search)
			for i, cafe := range cafes {
				cafeLower := strings.ToLower(cafe)
				assert.True(t, strings.Contains(cafeLower, searchLower),
					"cafe #%d (%q) does not contain %q (case-insensitive)",
					i+1, cafe, tc.search)
			}
		})
	}
}
