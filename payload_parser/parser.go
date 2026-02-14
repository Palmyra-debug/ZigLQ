package payload_parser

import (
	"ZigLQ/logger"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
)

type Payload struct {
	Level   string `json:"level"`
	Message string `json:"message"`
}

type DeviceData struct {
	FriendlyName string
	Linkquality  int
	Timestamp    time.Time
}

func ensureUTF8(b []byte) ([]byte, error) {
	if utf8.Valid(b) {
		return b, nil
	}

	reader := transform.NewReader(
		bytes.NewReader(b),
		charmap.Windows1251.NewDecoder(),
	)
	return io.ReadAll(reader)
}

// Извлекаем с текста информацию нужного типа
func MessageSelection(payload string) (DeviceData, error) {

	// Переменная для json структуры
	var payloadJson Payload

	decoded, err := ensureUTF8([]byte(payload))
	if err != nil {
		return DeviceData{}, err
	}

	if err := json.Unmarshal(decoded, &payloadJson); err != nil {
		return DeviceData{}, err
	}

	// Переменная для таблицы
	var result DeviceData
	result.Timestamp = time.Now()

	// Регулярка для извлечения имени устройства из темы
	topicRegex := regexp.MustCompile(`topic\s+'zigbee2mqtt/([^']+)'`)
	topicMatch := topicRegex.FindStringSubmatch(payloadJson.Message)

	if len(topicMatch) > 1 {
		result.FriendlyName = topicMatch[1]
	} else {
		logger.Log.Warn().Str("component", "parser").Msgf("Отсутствует поле friendly_name %s", payloadJson.Message)
	}

	// Регулярка для извлечения linkquality (ищем в строке как есть)
	linkRegex := regexp.MustCompile(`"linkquality":(\d+)`)
	linkMatch := linkRegex.FindStringSubmatch(payloadJson.Message)

	if len(linkMatch) > 1 {
		if linkquality, err := strconv.Atoi(linkMatch[1]); err == nil {
			result.Linkquality = linkquality
		} else {
			logger.Log.Warn().Str("component", "parser").Err(err).Msgf("Ошибка преобразования linkquality: %s", linkMatch[1])
		}
	} else {
		logger.Log.Warn().Str("component", "parser").Msgf("Отсутствует поле linkquality %s", payloadJson.Message)
	}
	return result, nil
}

// Открываем или создаём файл
func OpenOrCreateExcel(filename string) (*excelize.File, string, error) {
	sheet := "Sheet1"

	if _, err := os.Stat(filename); os.IsNotExist(err) {
		f := excelize.NewFile()
		// заголовки
		headers := []string{"Timestamp", "FriendlyName", "Linkquality"}
		for i, h := range headers {
			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
			f.SetCellValue(sheet, cell, h)
		}
		if err := f.SaveAs(filename); err != nil {
			return nil, "", err
		}
		return f, sheet, nil
	}

	f, err := excelize.OpenFile(filename)
	if err != nil {
		return nil, "", err
	}
	return f, sheet, nil
}

// Добавляем DeviceData только если linkquality изменился для этого FriendlyName
func SaveDeviceData(filename string, data DeviceData, difflq int64) error {
	f, sheet, err := OpenOrCreateExcel(filename)
	if err != nil {
		return err
	}

	// читаем все строки
	rows, err := f.GetRows(sheet)
	if err != nil {
		return err
	}

	lastLink := -1
	for i := len(rows) - 1; i > 0; i-- { // идём с конца
		row := rows[i]
		if len(row) >= 3 && row[1] == data.FriendlyName {
			if val, err := strconv.Atoi(row[2]); err == nil {
				lastLink = val
			}
			break
		}
	}
	diff := data.Linkquality - lastLink
	// если Linkquality изменился на 9 - добавляем строку
	if math.Abs(float64(diff)) >= float64(difflq) {
		newRow := len(rows) + 1
		f.SetCellValue(sheet, fmt.Sprintf("A%d", newRow), data.Timestamp.Format("2006-01-02 15:04:05"))
		f.SetCellValue(sheet, fmt.Sprintf("B%d", newRow), data.FriendlyName)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", newRow), data.Linkquality)

		if err := f.Save(); err != nil {
			return err
		}
	}
	return nil
}
