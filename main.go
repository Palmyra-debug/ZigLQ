package main

import (
	"ZigLQ/config"
	"ZigLQ/logger"
	"ZigLQ/mqtt"
	"ZigLQ/payload_parser"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {

	// 1. Загружаем конифгурацию
	cfg, err := config.LoadConfig("configuration.yaml")

	if err != nil {
		fmt.Printf("Ошибка загрузки конфигурации: %s\n", err)
		os.Exit(1)
	}

	// 2. Инициализация логгера
	logger.Init(cfg.Log.Level)

	logger.Log.Info().Str("component", "main").Msg("Конфигурация успешно загружена")

	// 3. MQTT client (callback pushes to dbWriteChan)
	mqttClient, err := mqtt.NewClient(
		cfg.MQTT.Host,       // Хост
		cfg.MQTT.ClientID,   // Клиент ID
		cfg.Topic.Subscribe, // Топики
		0,                   // QoS sub
		0,                   // QoS pub
		cfg.MQTT.Username,   // username
		cfg.MQTT.Password,   // password
		func(topic, payload string) {
			data, err := payload_parser.MessageSelection(payload)
			if err != nil {
				logger.Log.Debug().Str("component", "main").Err(err).Msg("Тип сообщения не соответствует ожидаемой структуре")
			} else {
				err := payload_parser.SaveDeviceData("ZigLQ.xlsx", data, cfg.Log.DiffLQ)
				if err != nil {
					logger.Log.Debug().Str("component", "main").Err(err).Msg("Ошибка сохранения строки")
				}
			}
		},
	)
	if err != nil {
		logger.Log.Fatal().Str("component", "main").Err(err).Msg("Ошибка инициализации клиента")
	}

	// 4. Корректное прекращение работы программы
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	<-stop // Ожидание стоп сигнала
	logger.Log.Info().Str("component", "main").Msg("Получен сигнал завершения работы программы")

	// Методом disconnect прерываем соединение
	if mqttClient != nil {
		// 250мс на отключение
		mqttClient.Disconnect(250)
		logger.Log.Info().Str("component", "main").Msg("Соединение MQTT-клиента разорвано")
	}

	logger.Log.Info().Str("component", "main").Msg("Завершение работы выполнено")
}
