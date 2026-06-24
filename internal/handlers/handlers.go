package handlers

import (
	"HTTP-Final/internal/service"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
	//"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func HandleMain(w http.ResponseWriter, _ *http.Request) {
	// получаем рабочую директорию
	wd, err := os.Getwd()
	if err != nil {
		http.Error(w, "ошибка", http.StatusInternalServerError)
		return
	}
	pd := filepath.Dir(wd)
	//fmt.Println(pd)
	data, err := os.ReadFile(filepath.Join(pd, "index.html"))
	//data, err := os.ReadFile("index.html")
	//defer data.Close()
	if err != nil {
		http.Error(w, "файл не найден", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}
func UploadHandler(w http.ResponseWriter, r *http.Request) {

	//парсим html-форму из файла index.html
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		log.Println("ошибка ParseMultipartForm:", err)
		http.Error(w, "ошибка парсинга формы", http.StatusBadRequest)
	}
	// выводим все поля формы
	log.Println("Form:", r.MultipartForm)

	//получаем файл из формы
	file, handler, err := r.FormFile("myFile")
	if err != nil {
		log.Println("ошибка FormFile:", err)
		http.Error(w, "ошибка загрузки файла", http.StatusBadRequest)
		return
	}
	defer file.Close()

	//читаем содержимое файла
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "ошибка чтения файла", http.StatusInternalServerError)
	}

	//конвертируем в функции из пакета service
	convString, err := service.Converter(string(data))
	if err != nil {
		http.Error(w, "ошибка конвертации", http.StatusInternalServerError)
		return
	}
	//log.Println("data: ", string(data))
	//log.Println("convString: ", convString)

	//ограничим работу
	//root, err := os.OpenRoot("HTTP-Final")

	//создаем директорию для файла записи
	if err := os.MkdirAll("uploads", 0755); err != nil {
		http.Error(w, "ошибка создания директории", http.StatusInternalServerError)
		return
	}

	//определяем расширение файла
	extension := filepath.Ext(handler.Filename)

	//создаем локальный файл для записи конвертации
	fileName := fmt.Sprint(time.Now().UTC().Format("02.01.2006_15:04:05") + extension)
	filePath := filepath.Join("uploads", fileName)
	resultFile, err := os.Create(filePath)
	//resultFile, err := root.Create(fileName)
	if err != nil {
		http.Error(w, "ошибка создания файла", http.StatusInternalServerError)
		return
	}
	defer resultFile.Close()

	//записываем конвертированную строку в новый файл
	_, err = resultFile.WriteString(convString)
	if err != nil {
		http.Error(w, "ошибка записи в файл", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	//w.Write([]byte("Файл успешно загружен и конвертирован"))
	fmt.Fprint(w, convString)

}
