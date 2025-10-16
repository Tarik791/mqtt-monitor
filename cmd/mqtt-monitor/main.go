package main

import (
    "log"
    "mqtt-monitor/internal/config"
    "mqtt-monitor/internal/mqtt"
    "mqtt-monitor/internal/storage"
)

func main() {
    cfg, err := config.LoadConfig()
    if err != nil {
        log.Fatalf("Failed to load config: %v", err)
    }

    db, err := storage.NewDB(cfg.DBDSN)
    if err != nil {
        log.Fatalf("Failed to connect to DB: %v", err)
    }
    defer db.Close()

    mqttClient := mqtt.NewClient(cfg.MQTTBroker, cfg.MQTTTopic, db)
    err = mqttClient.Connect()
    if err != nil {
        log.Fatalf("Failed to connect to MQTT broker: %v", err)
    }

    select {}
}
