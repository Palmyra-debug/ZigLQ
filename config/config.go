package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config - корневая структура конфигурации
type Config struct {
	MQTT  MQTTConfig  `yaml:"mqtt"`
	Log   LogConfig   `yaml:"log"`
	Topic TopicConfig `yaml:"topic"`
}

// MQTTConfig - конфигурация MQTT
type MQTTConfig struct {
	Host     string `yaml:"host"`
	ClientID string `yaml:"client_id"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

// LogConfig - конфигурация логирования
type LogConfig struct {
	Level  string `yaml:"level"`
	DiffLQ int64  `yaml:"diff_linkquality"`
}

// TopicConfig - конфигурация топиков
type TopicConfig struct {
	Subscribe string `yaml:"subscribe"`
}

// LoadConfig загружает и парсит YAML конфигурационный файл
func LoadConfig(path string) (*Config, error) {
	// Читаем файл
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Парсим YAML
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Устанавливаем значения по умолчанию
	cfg.setDefaults()

	return &cfg, nil
}

// setDefaults устанавливает значения по умолчанию
func (c *Config) setDefaults() {
	if c.MQTT.Host == "" {
		c.MQTT.Host = "tcp://localhost:1883"
	}

	if c.MQTT.ClientID == "" {
		c.MQTT.ClientID = "ZigLQ"
	}

	if c.Log.Level == "" {
		c.Log.Level = "info"
	}

	if c.Log.DiffLQ == -1 {
		c.Log.DiffLQ = 10
	}

	if c.Topic.Subscribe == "" {
		c.Topic.Subscribe = "zigbee2mqtt/#"
	}
}
