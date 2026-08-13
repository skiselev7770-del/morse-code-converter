package handlers

import (
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "разрешён только POST", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		log.Printf("ошибка парсинга формы: %v", err)
		http.Error(w, "ошибка парсинга формы", http.StatusInternalServerError)
		return
	}

	file, header, err := r.FormFile("myFile")
	if err != nil {
		log.Printf("ошибка получения файла из формы: %v", err)
		http.Error(w, "файл не найден в форме", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		log.Printf("ошибка чтения файла: %v", err)
		http.Error(w, "ошибка чтения данных файла", http.StatusInternalServerError)
		return
	}

	input := string(data)

	result, err := service.DetectAndConvert(input)
	if err != nil {
		log.Printf("ошибка конвертации: %v", err)
		http.Error(w, "ошибка конвертации данных", http.StatusInternalServerError)
		return
	}

	baseName := time.Now().UTC().Format(time.RFC3339)
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".txt"
	}
	resultFileName := baseName + ext

	outFile, err := os.Create(resultFileName)
	if err != nil {
		log.Printf("ошибка создания файла результата: %v", err)
		http.Error(w, "не удалось создать файл результата", http.StatusInternalServerError)
		return
	}
	defer outFile.Close()

	if _, err := outFile.Write([]byte(result)); err != nil {
		log.Printf("ошибка записи файла результата: %v", err)
		http.Error(w, "ошибка записи результата", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(result))

	w.Header().Set("Context-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte(result)); err != nil {
		log.Printf("ошибка при записи ответа клиенту: %v", err)
		return
	}
}
