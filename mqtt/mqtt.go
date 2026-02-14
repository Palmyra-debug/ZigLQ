package mqtt

import (
	"ZigLQ/logger"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// Client оборачивает paho mqtt.Client и сохраняет параметры подключения
type Client struct {
	mqtt.Client
	topics       string
	subscribeQoS byte
	publishQoS   byte
	onMessage    func(topics, payload string)
}

// NewClient создаёт и подключает MQTT клиента.
// onMessage вызывается при получении сообщения.
func NewClient(
	brokerURL string,
	clientID string,
	topics string,
	subscribeQoS byte,
	publishQoS byte,
	username string,
	password string,
	onMessage func(string, string),
) (*Client, error) {

	opts := mqtt.NewClientOptions()
	opts.AddBroker(brokerURL)
	opts.SetClientID(clientID)
	opts.AutoReconnect = true
	opts.CleanSession = false // сохраняем подписки на брокере
	// keep-alive и другие параметры можно выставить через opts

	// Логирование при потере соединения
	opts.OnConnectionLost = func(c mqtt.Client, err error) {
		logger.Log.Warn().Str("component", "mqtt").Err(err).Msg("Потеряно соединение с MQTT-брокером")
	}

	opts.OnConnect = func(c mqtt.Client) {
		logger.Log.Info().Str("component", "mqtt").Msg("Установлено соединение с MQTT-брокером")
		token := c.Subscribe(topics, subscribeQoS, func(cl mqtt.Client, msg mqtt.Message) {
			if onMessage != nil {
				onMessage(msg.Topic(), string(msg.Payload()))
			}
		})
		if token.Wait() && token.Error() != nil {
			logger.Log.Error().
				Str("component", "mqtt").
				Str("topic", topics).
				Uint8("qos", subscribeQoS).
				Err(token.Error()).
				Msg("Ошибка подписки при подключении")
		} else {
			logger.Log.Debug().
				Str("component", "mqtt").
				Str("topic", topics).
				Uint8("qos", subscribeQoS).
				Msg("Подписка на топик выполнена)")
		}
	}

	// Авторизация
	if username != "" {
		opts.SetUsername(username)
		logger.Log.Info().Str("component", "mqtt").Msg("Подписка на топик выполнена")
	} else {
		logger.Log.Info().Str("component", "mqtt").Msg("Имя пользователя MQTT не задано, подключение выполняется анонимно")
	}
	if password != "" {
		opts.SetPassword(password)
	}

	// Создаём клиента и подключаемся
	pclient := mqtt.NewClient(opts)
	if token := pclient.Connect(); token.Wait() && token.Error() != nil {
		logger.Log.Error().Err(token.Error()).Str("component", "mqtt").Msg("Не удалось подключиться к MQTT-брокеру")
		return nil, token.Error()
	}

	// Клиент успешно подключён — создаём wrapper
	m := &Client{
		Client:       pclient,
		topics:       topics,
		subscribeQoS: subscribeQoS,
		publishQoS:   publishQoS,
		onMessage:    onMessage,
	}

	// (Подписки уже выполняются в OnConnect, поэтому здесь ничего дополнительно не нужно.)
	logger.Log.Info().Str("component", "mqtt").Msg("Инициализация MQTT-клиента и установка соединения выполнены")
	return m, nil
}

// Publish публикует сообщение в топик
func (m *Client) Publish(topic, value string) {
	token := m.Client.Publish(topic, m.publishQoS, false, value)
	if token.Wait() && token.Error() != nil {
		logger.Log.Error().
			Str("component", "mqtt").
			Err(token.Error()).
			Msg("Ошибка публикации команды")
	} else {
		logger.Log.Info().
			Str("component", "mqtt").
			Str("topic", topic).
			Uint8("qos", m.publishQoS).
			Str("value", value).
			Msg("Команда опубликована")
	}
}

// Disconnect корректно отключает клиента (quiesce — миллисекунды ожидания)
func (m *Client) Disconnect(quiesce uint) {
	// paho Client.Disconnect принимает миллисекунды ожидания
	m.Client.Disconnect(quiesce)
	logger.Log.Info().Str("component", "mqtt").Msg("Клиент MQTT отключен")
}
