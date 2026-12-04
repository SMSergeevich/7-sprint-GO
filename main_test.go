package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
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

	// Полное количество кафе в Москве и ожидаемое значение для count=100.
	moscowTotal := len(cafeList["moscow"])
	wantFor100 := moscowTotal
	if wantFor100 > 100 {
		wantFor100 = 100
	}

	requests := []struct {
		count int // передаваемое значение count
		want  int // ожидаемое количество кафе в ответе
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, wantFor100},
	}

	for _, v := range requests {
		params := url.Values{}
		params.Set("city", "moscow")
		params.Set("count", strconv.Itoa(v.count))

		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/cafe?"+params.Encode(), nil)
		handler.ServeHTTP(response, req)

		// Запрос должен быть успешно обработан.
		require.Equal(t, http.StatusOK, response.Code, "count=%d", v.count)

		body := strings.TrimSpace(response.Body.String())
		var got int
		if body != "" {
			got = len(strings.Split(body, ","))
		}

		assert.Equal(t, v.want, got, "count=%d", v.count)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, v := range requests {
		params := url.Values{}
		params.Set("city", "moscow")
		params.Set("search", v.search)

		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/cafe?"+params.Encode(), nil)
		handler.ServeHTTP(response, req)

		// Запрос должен быть успешно обработан.
		require.Equal(t, http.StatusOK, response.Code, "search=%q", v.search)

		body := strings.TrimSpace(response.Body.String())
		var names []string
		if body != "" {
			names = strings.Split(body, ",")
		}

		// Проверяем количество найденных кафе.
		assert.Equal(t, v.wantCount, len(names), "search=%q", v.search)

		// Проверяем, что каждое название содержит подстроку (без учёта регистра).
		searchLower := strings.ToLower(v.search)
		for _, name := range names {
			assert.Contains(t, strings.ToLower(name), searchLower,
				"search=%q, name=%q", v.search, name)
		}
	}
}
