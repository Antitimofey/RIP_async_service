package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Структура для расчета fitting_time
type FittingTimeRequest struct {
	Pk          int `json:"pk"`
	DatasetSize int `json:"dataset_size"`
	Epochs      int `json:"epochs"`
	GpusCnt     int `json:"gpus_cnt"`
}

// Структура для отправки результата
type FittingTimeResult struct {
	Pk         int     `json:"pk"`
	FittingTime float64 `json:"fitting_time"`
	Token      string  `json:"token"`
}

// Константа для псевдо-авторизации
const AuthToken = "secret123"

// Функция для расчета времени обучения (с задержкой)
func calculateFittingTime(datasetSize, epochs, gpusCnt int) float64 {
	// Имитация долгого расчета (5-10 секунд)
	sleepTime := 20 + rand.Intn(6) // Случайное время от 5 до 10 секунд
	time.Sleep(time.Duration(sleepTime) * time.Second)
	
	// Расчет по вашей формуле: (dataset_size * epochs) / (gpus_cnt * 1000)
	fittingTime := float64(datasetSize*epochs) / float64(gpusCnt*1000)
	
	return fittingTime
}

// Функция для отправки PUT-запроса к основному серверу
func performPUTRequest(url string, data FittingTimeResult) (*http.Response, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("PUT", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+AuthToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()
	return resp, nil
}

// Функция для отправки статуса в отдельной горутине
func sendFittingTime(pk int, datasetSize int, epochs int, gpusCnt int, url string) {
	fmt.Printf("Starting calculation for aimodel PK: %d\n", pk)
	
	// Выполнение расчетов
	fittingTime := calculateFittingTime(datasetSize, epochs, gpusCnt)
	
	fmt.Printf("Calculation completed for aimodel PK: %d, fitting_time: %.2f\n", pk, fittingTime)

	// Подготовка данных для отправки
	data := FittingTimeResult{
		Pk:         pk,
		FittingTime: fittingTime,
		Token:      AuthToken,
	}

	// Отправка PUT-запроса к основному серверу
	_, err := performPUTRequest(url, data)
	if err != nil {
		fmt.Printf("Error sending fitting time for pk %d: %v\n", pk, err)
		return
	}

	fmt.Printf("Fitting time sent successfully for pk: %d\n", pk)
}

func main() {
	r := gin.Default()

	// Обработчик POST-запроса для расчета fitting_time
	r.POST("/calculate_fitting_time", func(c *gin.Context) {
		var requestData FittingTimeRequest
		
		// Парсинг JSON из тела запроса
		if err := c.BindJSON(&requestData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON format"})
			return
		}

		// Проверка обязательных полей
		if requestData.Pk == 0 || requestData.DatasetSize == 0 || requestData.Epochs == 0 || requestData.GpusCnt == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "All fields (pk, dataset_size, epochs, gpus_cnt) are required"})
			return
		}

		// Запуск горутины для асинхронного расчета
		go sendFittingTime(
			requestData.Pk,
			requestData.DatasetSize,
			requestData.Epochs,
			requestData.GpusCnt,
			"http://localhost:8000/api/aimodel/update_fitting_time/", // Замените на ваш URL
		)

		c.JSON(http.StatusOK, gin.H{
			"message": "Fitting time calculation initiated",
			"pk":      requestData.Pk,
		})
	})

	// Запуск сервера на порту 8081
	fmt.Println("Starting async service on port 8081...")
	r.Run(":8081")
}