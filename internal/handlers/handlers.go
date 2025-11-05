package handlers

import (
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

type Handlers struct {
	logger *log.Logger
}

func New(l *log.Logger) *Handlers {
	return &Handlers{logger: l}
}

// GET /
func (h *Handlers) Index(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	http.ServeFile(w, r, "index.html")
}

// POST /upload
func (h *Handlers) Upload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Разбираем multipart-форму (до 10 МБ в память)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "parse form error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	f, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "get file error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		http.Error(w, "read file error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	input := string(data)

	// Автоопределение и конвертация
	converted, err := service.AutoConvert(input)
	if err != nil {
		http.Error(w, "convert error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Генерация имени выходного файла
	ext := filepath.Ext(header.Filename)
	ts := time.Now().UTC().Format("20060102T150405Z0700")
	outName := "converted_" + ts + ext

	// Записываем локальный файл (демонстрационная цель по ТЗ)
	if err := os.WriteFile(outName, []byte(converted), 0o644); err != nil {
		http.Error(w, "write file error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Возвращаем результат конвертации
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(strings.TrimSpace(converted)))
}
