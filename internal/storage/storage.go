package storage

import (
    "github.com/jmoiron/sqlx"
    _ "github.com/go-sql-driver/mysql"
)

type DB struct {
    conn *sqlx.DB
}

func NewDB(dsn string) (*DB, error) {
    db, err := sqlx.Connect("mysql", dsn)
    if err != nil {
        return nil, err
    }
    return &DB{conn: db}, nil
}

func (db *DB) Close() error {
    return db.conn.Close()
}

func (db *DB) SaveData(topic, payload string) error {
    query := `INSERT INTO mqtt_data (topic, payload) VALUES (?, ?)`
    _, err := db.conn.Exec(query, topic, payload)
    return err
}
