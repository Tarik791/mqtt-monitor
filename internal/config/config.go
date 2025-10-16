package config

import (
    "fmt"
    "os"
    "errors"
    "github.com/joho/godotenv"
)

type Config struct {
    MQTTBroker string
    MQTTTopic  string
    DBDSN      string
}

func LoadConfig() (*Config, error) {
    // Učitaj .env fajl (možeš i proslediti putanju ako nije u rootu)
    err := godotenv.Load()
    if err != nil {
        return nil, fmt.Errorf("error loading .env file: %w", err)
    }

    broker := os.Getenv("MQTT_BROKER")
    topic := os.Getenv("MQTT_TOPIC")
    
    dbHost := os.Getenv("DB_HOST")
    dbPort := os.Getenv("DB_PORT")
    dbUser := os.Getenv("DB_USER")
    dbPassword := os.Getenv("DB_PASSWORD")
    dbName := os.Getenv("DB_NAME")

    if broker == "" || topic == "" || dbHost == "" || dbPort == "" || dbUser == "" || dbPassword == "" || dbName == "" {
        return nil, errors.New("missing env variables")
    }

    // Pravi MySQL DSN: user:password@tcp(host:port)/dbname
dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", dbUser, dbPassword, dbHost, dbPort, dbName)

    return &Config{
        MQTTBroker: broker,
        MQTTTopic:  topic,
        DBDSN:      dsn,
    }, nil
}
