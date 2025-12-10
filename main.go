package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// Константы вынесены для легкой конфигурации и читаемости.
const (
	// URL для получения статистики. Может быть переопределен переменной окружения STATS_URL.
	defaultStatsURL = "http://srv.msk01.gigacorp.local/_stats"

	// Максимальное количество последовательных ошибок перед завершением.
	maxErrorCount = 3

	// Пороги для метрик.
	loadAverageLimit = 30.0
	memUsageLimit    = 80.0
	diskUsageLimit   = 90.0
	netUsageLimit    = 90.0
)

// Сообщение об ошибке, как того требует задание.
const unableToFetchMessage = "Unable to fetch server statistic"

func main() {
	errorCount := 0
	statsURL := getStatsURL()

	// Бесконечный цикл для периодического опроса.
	for {
		resp, err := http.Get(statsURL)
		if err != nil {
			if handleError(&errorCount) {
				break // Выход из цикла, если достигнут лимит ошибок.
			}
			time.Sleep(1 * time.Second)
			continue
		}

		// Обработка ответа, статус которого не 200 OK.
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			if handleError(&errorCount) {
				break
			}
			time.Sleep(1 * time.Second)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			if handleError(&errorCount) {
				break
			}
			time.Sleep(1 * time.Second)
			continue
		}

		// Проверка формата данных. Ожидается 7 частей, разделенных запятой.
		parts := strings.Split(strings.TrimSpace(string(body)), ",")
		if len(parts) != 7 {
			if handleError(&errorCount) {
				break
			}
			time.Sleep(1 * time.Second)
			continue
		}

		// Если мы дошли до сюда, значит, данные получены успешно. Сбрасываем счетчик ошибок.
		errorCount = 0

		// Обработка каждой метрики.
		processLoadAverage(parts[0])
		processMemory(parts[1], parts[2])
		processDisk(parts[3], parts[4])
		processNetwork(parts[5], parts[6])

		time.Sleep(1 * time.Second)
	}
}

// getStatsURL возвращает URL для статистики из переменной окружения или значение по умолчанию.
func getStatsURL() string {
	if url := os.Getenv("STATS_URL"); url != "" {
		return url
	}
	return defaultStatsURL
}

// handleError увеличивает счетчик ошибок и выводит сообщение, если достигнут лимит.
// Возвращает true, если лимит достигнут и нужно прервать работу.
func handleError(errorCount *int) bool {
	(*errorCount)++
	if *errorCount >= maxErrorCount {
		fmt.Println(unableToFetchMessage)
		return true // Сигнал для завершения цикла.
	}
	return false
}

// processLoadAverage обрабатывает метрику Load Average.
func processLoadAverage(part string) {
	loadAverage, err := strconv.ParseFloat(part, 64)
	if err != nil {
		// Ошибки парсинга не увеличивают счетчик 'unable to fetch',
		// так как это ошибка формата данных, которая уже обработана.
		// Но мы можем логировать их для отладки.
		return
	}
	if loadAverage > loadAverageLimit {
		fmt.Printf("Load Average is too high: %.2f\n", loadAverage)
	}
}

// processMemory обрабатывает метрику использования памяти.
func processMemory(totalMemStr, usedMemStr string) {
	totalMem, err := strconv.ParseInt(totalMemStr, 10, 64)
	if err != nil || totalMem == 0 {
		return
	}
	usedMem, err := strconv.ParseInt(usedMemStr, 10, 64)
	if err != nil {
		return
	}

	memUsage := float64(usedMem) / float64(totalMem) * 100
	if memUsage > memUsageLimit {
		fmt.Printf("Memory usage too high: %.0f%%\n", memUsage)
	}
}

// processDisk обрабатывает метрику использования диска.
func processDisk(totalDiskStr, usedDiskStr string) {
	totalDisk, err := strconv.ParseInt(totalDiskStr, 10, 64)
	if err != nil || totalDisk == 0 {
		return
	}
	usedDisk, err := strconv.ParseInt(usedDiskStr, 10, 64)
	if err != nil {
		return
	}

	diskUsage := float64(usedDisk) / float64(totalDisk) * 100
	if diskUsage > diskUsageLimit {
		freeDiskMB := (totalDisk - usedDisk) / 1024 / 1024
		fmt.Printf("Free disk space is too low: %d Mb left\n", freeDiskMB)
	}
}

// processNetwork обрабатывает метрику использования сети.
func processNetwork(totalNetStr, usedNetStr string) {
	totalNet, err := strconv.ParseInt(totalNetStr, 10, 64)
	if err != nil || totalNet == 0 {
		return
	}
	usedNet, err := strconv.ParseInt(usedNetStr, 10, 64)
	if err != nil {
		return
	}

	netUsage := float64(usedNet) / float64(totalNet) * 100
	if netUsage > netUsageLimit {
		// 1 байт/с = 8 бит/с. 1 Мбит/с = 1,000,000 бит/с.
		// (байт/с * 8) / 1,000,000 = Мбит/с
		availableNetMbit := float64(totalNet-usedNet) * 8 / 1000000
		fmt.Printf("Network bandwidth usage high: %.2f Mbit/s available\n", availableNetMbit)
	}
}
