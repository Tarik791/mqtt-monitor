package mqtt

import (
    "log"
    mqtt "github.com/eclipse/paho.mqtt.golang"
    "mqtt-monitor/internal/storage"
)

type Client struct {
    broker   string
    topic    string
    client   mqtt.Client
    storage  *storage.DB
}

func NewClient(broker, topic string, db *storage.DB) *Client {
    return &Client{
        broker:  broker,
        topic:   topic,
        storage: db,
    }
}

func (c *Client) Connect() error {
    opts := mqtt.NewClientOptions().AddBroker(c.broker).SetClientID("go_mqtt_client")
    opts.SetDefaultPublishHandler(c.messageHandler)
    c.client = mqtt.NewClient(opts)
    if token := c.client.Connect(); token.Wait() && token.Error() != nil {
        return token.Error()
    }

    if token := c.client.Subscribe(c.topic, 0, nil); token.Wait() && token.Error() != nil {
        return token.Error()
    }

    log.Printf("Subscribed to topic %s", c.topic)
    return nil
}

func (c *Client) messageHandler(client mqtt.Client, msg mqtt.Message) {
    payload := string(msg.Payload())
    log.Printf("Received message on topic %s: %s", msg.Topic(), payload)

    err := c.storage.SaveData(msg.Topic(), payload)
    if err != nil {
        log.Printf("Failed to save data: %v", err)
    }
}
