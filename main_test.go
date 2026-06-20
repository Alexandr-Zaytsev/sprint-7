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

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct { // убрал поле want, тк нельзя точно определить его для
		count int // каждого города на этапе объявления request
	}{
		{
			count: 0,
		},
		{
			count: 1,
		},
		{
			count: 2,
		},
		{
			count: 100,
		},
	}

	var cities []string
	for city, _ := range cafeList {
		cities = append(cities, city) // достаем города из cafeList
	}

	for _, v := range requests {
		for _, ct := range cities {
			response := httptest.NewRecorder()
			req := httptest.NewRequest("GET", fmt.Sprintf("/cafe?count=%d&city=%s", v.count, ct), nil)
			handler.ServeHTTP(response, req)

			require.Equal(t, http.StatusOK, response.Code) // проверяем, что запрос 200

			var lengthBody int
			bodies := strings.Split(response.Body.String(), ",")
			if bodies[0] == "" { // метод Split всегда будет содержать минимум 1 строку c значением ""
				bodies = []string{} // значит когда мы получаем такую строку
			} // то слайс полученный методом Split надо сделать пустым
			lengthBody = len(bodies)

			expect := min(v.count, len(cafeList[ct]))
			assert.Equal(t, lengthBody, expect)
		}
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	request := []struct {
		search    string
		wantCount int
	}{
		{
			search:    "фасоль",
			wantCount: 0,
		},
		{
			search:    "кофе",
			wantCount: 2,
		},
		{
			search:    "вилка",
			wantCount: 1,
		},
	}

	for _, v := range request {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", fmt.Sprintf("/cafe?search=%s&city=moscow", v.search), nil)
		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code) // проверяем, что запрос 200

		bodies := strings.Split(response.Body.String(), ",")
		var lengthBody int
		if bodies[0] == "" { // метод Split всегда будет содержать минимум 1 строку c значением ""
			bodies = []string{} // значит когда мы получаем такую строку
		} // то слайс полученный методом Split надо сделать пустым
		lengthBody = len(bodies)

		for _, body := range bodies {
			lowerBody := strings.ToLower(body)
			assert.True(t, strings.Contains(lowerBody, v.search), true)
		}

		expect := min(v.wantCount, len(cafeList["moscow"]))
		assert.Equal(t, lengthBody, expect)
	}
}
