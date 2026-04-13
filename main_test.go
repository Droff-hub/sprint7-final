package main

import (
    "fmt"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"

    "github.com/stretchr/testify/assert"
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

    // Получаем полный список кафе в Москве (без параметра count)
    urlAll := "/cafe?city=moscow"
    responseAll := httptest.NewRecorder()
    requestAll := httptest.NewRequest("GET", urlAll, nil)
    handler.ServeHTTP(responseAll, requestAll)
    assert.Equal(t, http.StatusOK, responseAll.Code)

    bodyAll := strings.TrimSpace(responseAll.Body.String())
    var allCafes []string
    if bodyAll != "" {
        allCafes = strings.Split(bodyAll, ",")
    }
    totalMoscow := len(allCafes)

    requests := []struct {
        count int
        want  int
    }{
        {count: 0, want: 0},
        {count: 1, want: 1},
        {count: 2, want: 2},
        {count: 100, want: totalMoscow},
    }

    for _, req := range requests {
        url := fmt.Sprintf("/cafe?city=moscow&count=%d", req.count)
        response := httptest.NewRecorder()
        request := httptest.NewRequest("GET", url, nil)
        handler.ServeHTTP(response, request)

        assert.Equal(t, http.StatusOK, response.Code, "неверный статус для count=%d", req.count)

        body := strings.TrimSpace(response.Body.String())
        var cafes []string
        if body != "" {
            cafes = strings.Split(body, ",")
        }
        actualCount := len(cafes)
        assert.Equal(t, req.want, actualCount, "неверное количество кафе для count=%d", req.count)
    }
}

func TestCafeSearch(t *testing.T) {
    handler := http.HandlerFunc(mainHandle)

    requests := []struct {
        search    string
        wantCount int
        contains  string
    }{
        {search: "фасоль", wantCount: 0, contains: ""},
        {search: "кофе", wantCount: 2, contains: "кофе"},
        {search: "вилка", wantCount: 1, contains: "вилка"},
    }

    for _, req := range requests {
        url := fmt.Sprintf("/cafe?city=moscow&search=%s", req.search)
        response := httptest.NewRecorder()
        request := httptest.NewRequest("GET", url, nil)
        handler.ServeHTTP(response, request)

        assert.Equal(t, http.StatusOK, response.Code, "неверный статус для search=%s", req.search)

        body := strings.TrimSpace(response.Body.String())
        var cafes []string
        if body != "" {
            cafes = strings.Split(body, ",")
        }

        assert.Equal(t, req.wantCount, len(cafes), "неверное количество кафе для search=%s", req.search)

        for _, cafe := range cafes {
            lowerCafe := strings.ToLower(cafe)
            if req.contains != "" {
                assert.Contains(t, lowerCafe, req.contains,
                    "кафе '%s' не содержит подстроку '%s'", cafe, req.search)
            }
        }
    }
}