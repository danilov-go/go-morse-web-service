package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/danilov-go/go-morse-web-service/internal/service"
)

// OpenHandler отображает главную страницу с формой загрузки файла
func OpenHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeFile(w, r, "./index.html")
}

// ParsHandler обрабатывает POST-запрос с файлом, выполняет конвертацию и сохраняет результат на сервере.
func ParsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, fmt.Sprintf("Сервер не поддерживает %s запросы", r.Method), http.StatusBadRequest)
		return
	}
	r.ParseMultipartForm(10 << 20) // 10 MB
	file, handler, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Ошибка при получении файла", http.StatusBadRequest)
		return
	}
	defer file.Close()
	strByte, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "ошибка при получении слайса", http.StatusBadRequest)
		return
	}
	str := string(strByte)
	strConvert, err := service.ConvertMorse(str)
	if err != nil {
		http.Error(w, "Ошибка конвертации файла", http.StatusInternalServerError)
		return
	}
	expansion := filepath.Ext(handler.Filename)
	if err := os.WriteFile(time.Now().UTC().String()+expansion, []byte(strConvert), 0755); err != nil {
		http.Error(w, "Ошибка записи в файл", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err = w.Write([]byte(strConvert))
	if err != nil {
		http.Error(w, "Ошибка вывода ответа", http.StatusInternalServerError)
		return
	}
}
