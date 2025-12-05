package main

import (
	"database/sql"

	"fmt"

	"time"

	// Убедитесь, что эта библиотека импортирована

	_ "modernc.org/sqlite"
)

// ParcelStatus представляет статус посылки

type ParcelStatus string

// Константы статусов посылок

const (
	ParcelStatusRegistered ParcelStatus = "registered"

	ParcelStatusSent ParcelStatus = "sent"

	ParcelStatusDelivered ParcelStatus = "delivered"
)

// Parcel структура для хранения данных о посылке

type Parcel struct {
	Number int

	Client int

	Status ParcelStatus

	Address string

	CreatedAt string
}

// ParcelStore структура хранилища для работы с БД

type ParcelStore struct {
	db *sql.DB
}

// NewParcelStore создает и возвращает хранилище посылок

func NewParcelStore(db *sql.DB) *ParcelStore {

	return &ParcelStore{db: db}

}

// createTable создает таблицу parcel, если она еще не создана

func createTable(db *sql.DB) error {

	_, err := db.Exec(`

        CREATE TABLE IF NOT EXISTS parcel (

            number INTEGER PRIMARY KEY AUTOINCREMENT,

            client INTEGER,

            status TEXT,

            address TEXT,

            created_at TEXT

        );

    `)

	return err

}

// Add добавляет в базу данных новую посылку

func (s *ParcelStore) Add(p Parcel) (int, error) {

	res, err := s.db.Exec(

		"INSERT INTO parcel (client, status, address, created_at) VALUES (:client, :status, :address, :created_at)",

		sql.Named("client", p.Client),

		sql.Named("status", ParcelStatusRegistered),

		sql.Named("address", p.Address),

		sql.Named("created_at", time.Now().Format("2006-01-02 15:04:05")),
	)

	if err != nil {

		return 0, fmt.Errorf("ошибка при добавлении посылки: %w", err)

	}

	id, err := res.LastInsertId()

	if err != nil {

		return 0, fmt.Errorf("ошибка при получении ID последней вставленной строки: %w", err)

	}

	return int(id), nil

}

// Get возвращает посылку по номеру

func (s *ParcelStore) Get(number int) (Parcel, error) {

	p := Parcel{}

	row := s.db.QueryRow("SELECT number, client, status, address, created_at FROM parcel WHERE number = :number", sql.Named("number", number))

	err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)

	if err != nil {

		return Parcel{}, err

	}

	return p, nil

}

// GetByClient возвращает список посылок по id клиента

func (s *ParcelStore) GetByClient(client int) ([]Parcel, error) {

	rows, err := s.db.Query("SELECT number, client, status, address, created_at FROM parcel WHERE client = :client", sql.Named("client", client))

	if err != nil {

		return nil, fmt.Errorf("ошибка при выполнении запроса GetByClient: %w", err)

	}

	defer rows.Close()

	var parcels []Parcel

	for rows.Next() {

		p := Parcel{}

		err := rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)

		if err != nil {

			return nil, fmt.Errorf("ошибка при сканировании строк в GetByClient: %w", err)

		}

		parcels = append(parcels, p)

	}

	if err := rows.Err(); err != nil {

		return nil, fmt.Errorf("ошибка итерации строк в GetByClient: %w", err)

	}

	return parcels, nil

}

// SetStatus обновляет статус посылки

func (s *ParcelStore) SetStatus(number int, status ParcelStatus) error {

	res, err := s.db.Exec("UPDATE parcel SET status = :status WHERE number = :number",

		sql.Named("status", status),

		sql.Named("number", number),
	)

	if err != nil {

		return fmt.Errorf("ошибка при обновлении статуса: %w", err)

	}

	rowsAffected, err := res.RowsAffected()

	if err != nil {

		return fmt.Errorf("ошибка при получении RowsAffected: %w", err)

	}

	if rowsAffected == 0 {

		return sql.ErrNoRows // Ничего не было обновлено

	}

	return nil

}

// SetAddress обновляет адрес для посылки со статусом "registered"

func (s *ParcelStore) SetAddress(number int, address string) error {

	res, err := s.db.Exec("UPDATE parcel SET address = :address WHERE number = :number AND status = :status",

		sql.Named("address", address),

		sql.Named("number", number),

		sql.Named("status", ParcelStatusRegistered),
	)

	if err != nil {

		return fmt.Errorf("ошибка при обновлении адреса: %w", err)

	}

	rowsAffected, err := res.RowsAffected()

	if err != nil {

		return fmt.Errorf("ошибка при получении RowsAffected: %w", err)

	}

	if rowsAffected == 0 {

		return sql.ErrNoRows // Либо посылки нет, либо статус не 'registered'

	}

	return nil

}

// Delete удаляет посылку со статусом "registered"

func (s *ParcelStore) Delete(number int) error {

	res, err := s.db.Exec("DELETE FROM parcel WHERE number = :number AND status = :status",

		sql.Named("number", number),

		sql.Named("status", ParcelStatusRegistered),
	)

	if err != nil {

		return fmt.Errorf("ошибка при удалении посылки: %w", err)

	}

	rowsAffected, err := res.RowsAffected()

	if err != nil {

		return fmt.Errorf("ошибка при получении RowsAffected: %w", err)

	}

	if rowsAffected == 0 {

		return sql.ErrNoRows // Либо посылки нет, либо статус не 'registered'

	}

	return nil

}
