package tests

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppIntegration(t *testing.T) {
	_, b, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(b), "..")
	binaryPath := filepath.Join(root, "app")
	cmd := exec.Command(binaryPath)
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Start()
	require.NoError(t, err)
	defer cmd.Process.Kill()
	time.Sleep(1 * time.Second)

	t.Cleanup(func() {
		files, _ := os.ReadDir(root)
		for _, f := range files {
			name := f.Name()
			if !f.IsDir() && len(name) > 4 && name[:3] == "202" && filepath.Ext(name) != ".go" {
				_ = os.Remove(filepath.Join(root, name))
			}
		}
	})
	testCases := []struct {
		name     string
		fileName string
		expected string
	}{
		{
			name:     "Morse to Text",
			fileName: "test",
			expected: "ПРИВЕТ",
		},
		{
			name:     "Text to Morse",
			fileName: "test12",
			expected: ".--. .-. .. .-- . -",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			filePath := filepath.Join(root, tc.fileName)
			body := &bytes.Buffer{}
			writer := multipart.NewWriter(body)
			part, err := writer.CreateFormFile("myFile", tc.fileName)
			require.NoError(t, err)
			fileContent, err := os.ReadFile(filePath)
			require.NoError(t, err)
			part.Write(fileContent)
			writer.Close()
			url := "http://localhost:8080/upload"
			req, err := http.NewRequest(http.MethodPost, url, body)
			require.NoError(t, err)
			req.Header.Set("Content-Type", writer.FormDataContentType())
			client := &http.Client{Timeout: 5 * time.Second}
			resp, err := client.Do(req)

			if err != nil {
				t.Fatalf("Ошибка запроса: %v. Логи сервера: %s", err, stderr.String())
			}
			defer resp.Body.Close()
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			resData, _ := io.ReadAll(resp.Body)
			assert.Equal(t, tc.expected, string(bytes.TrimSpace(resData)))
		})
	}
}
