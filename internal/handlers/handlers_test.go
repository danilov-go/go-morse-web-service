package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestOpenHandler проверяет отдачу главной страницы
func TestOpenHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	OpenHandler(rr, req)
	assert.Equal(t, http.StatusOK, rr.Code, "Должен быть статус 200")
	assert.Equal(t, "text/html; charset=utf-8", rr.Header().Get("Content-Type"))
}

// TestParsHandler_WrongMethod проверяет ограничение по методу запроса
func TestParsHandler_WrongMethod(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/upload", nil)
	rr := httptest.NewRecorder()
	ParsHandler(rr, req)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Contains(t, rr.Body.String(), "Сервер не поддерживает GET запросы")
}

// TestParsHandler_NoFile проверяет ошибку, если файл не передан
func TestParsHandler_NoFile(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/upload", nil)
	req.Header.Set("Content-Type", "multipart/form-data; boundary=something")
	rr := httptest.NewRecorder()
	ParsHandler(rr, req)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Contains(t, rr.Body.String(), "Ошибка при получении файла")
}
