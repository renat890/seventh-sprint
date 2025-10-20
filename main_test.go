package main

import (
	"fmt"
	"io"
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
	city := "moscow"

	testCases := []struct{
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: min(100, len(cafeList[city]))},
	}

	for _, tc := range testCases {
		reqStr := fmt.Sprintf("/cafe?count=%d&city=%s", tc.count, city)
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", reqStr, nil)
		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		body, _ := io.ReadAll(response.Result().Body)
		bodyStr := string(body)

		var cafeActual []string
		if bodyStr == "" {
			cafeActual = []string{}
		} else {
			cafeActual = strings.Split(bodyStr, ",")
		}
		
		assert.Equal(t, tc.want, len(cafeActual), cafeActual)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	city := "moscow"
	testCases := []struct{
		search string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, tc := range testCases {
		reqStr := fmt.Sprintf("/cafe?city=%s&search=%s", city, tc.search)
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", reqStr, nil)
		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		body,_ := io.ReadAll(response.Result().Body)
		bodyStr := string(body)

		var cafeActual []string
		if bodyStr == "" {
			cafeActual = []string{}
		} else {
			cafeActual = strings.Split(bodyStr, ",")
		}

		for _, cafe := range cafeActual {
			assert.Contains(t, strings.ToLower(cafe), strings.ToLower(tc.search))
		}
	}
}