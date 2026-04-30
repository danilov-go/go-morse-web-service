package main

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/danilov-go/go-morse-web-service/internal/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFormUploadIntegration(t *testing.T) {
	// 1. Запускаем твой сервер в фоне
	srv := server.New(nil) // Передаем nil или обычный логгер
	go srv.Server.ListenAndServe()
	time.Sleep(100 * time.Millisecond) // Ждем запуска

	assert := assert.New(t)

	// Файлы для проверки
	files := []string{"test", "test12"}

	for _, fileName := range files {
		t.Run("Загрузка через форму файла "+fileName, func(t *testing.T) {

			// --- ИМИТАЦИЯ РАБОТЫ ФОРМЫ ---
			body := &bytes.Buffer{}
			writer := multipart.NewWriter(body)

			// Создаем "поле" файла в форме (название поля "myFile" должно совпадать с твоим handlers)
			part, err := writer.CreateFormFile("myFile", fileName)
			require.NoError(t, err)

			// Читаем реальный файл с диска и пишем его в "форму"
			fileContent, err := os.ReadFile(fileName)
			require.NoError(t, err)
			part.Write(fileContent)

			// Закрываем writer, чтобы добавились границы (boundaries) формы
			writer.Close()

			// --- ОТПРАВКА ЗАПРОСА ---
			req, err := http.NewRequest(http.MethodPost, "http://localhost:8080/upload", body)
			require.NoError(t, err)

			// ОБЯЗАТЕЛЬНО: устанавливаем Content-Type с границей (boundary)
			req.Header.Set("Content-Type", writer.FormDataContentType())

			client := &http.Client{}
			resp, err := client.Do(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			// --- ПРОВЕРКА ---
			assert.Equal(http.StatusOK, resp.StatusCode)

			resData, _ := io.ReadAll(resp.Body)
			assert.NotEmpty(resData)

			// Печатаем результат для наглядности в консоли (запускать с флагом -v)
			t.Logf("Файл %s успешно сконвертирован. Результат: %s", fileName, string(resData))
		})
	}
}
