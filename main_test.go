package main

import (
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
	requests := []struct {
		count string
		want  int
	}{
		{count: "0", want: 0},
		{count: "1", want: 1},
		{count: "2", want: 2},
		{count: "100", want: len(cafeList[city])}, //я не понял, что значит минимум из общего, а так же что значит "и 100"
	}
	for _, v := range requests {
		request := "/cafe?city=" + city + "&count=" + v.count
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", request, nil)

		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)
		masAnswer := strings.Split(strings.TrimSpace(response.Body.String()), ",")
		var result []string
		for _, p := range masAnswer {
			if p != "" { // отбрасываем пустые
				result = append(result, p)
			}
		}
		assert.Equal(t, v.want, len(result))
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	city := "moscow"
	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}
	for _, v := range requests {
		request := "/cafe?city=" + city + "&search=" + v.search
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", request, nil)

		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)
		masAnswer := strings.Split(strings.TrimSpace(response.Body.String()), ",")
		var result []string
		for _, p := range masAnswer {
			if p != "" { // отбрасываем пустые
				result = append(result, p)
			}
		}
		for _, value := range result {
			UppValue := strings.ToUpper(value)
			UppSearch := strings.ToUpper(v.search)
			assert.Equal(t, true, strings.Contains(UppValue, UppSearch), v.search)
		}
		assert.Equal(t, v.wantCount, len(result))
	}
}
