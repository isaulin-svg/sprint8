package main

import (
	"database/sql"

	"testing"

	"time"

	_ "modernc.org/sqlite"
)

// Функция-помощник для создания и очистки таблицы перед каждым тестом

func clearTable(db *sql.DB) error {

	// Удаляем все записи

	_, err := db.Exec("DELETE FROM parcel")

	if err != nil {

		return err

	}

	// Сбрасываем счетчик автоинкремента, чтобы ID начинался с 1

	_, err = db.Exec("DELETE FROM sqlite_sequence WHERE name='parcel'")

	return err

}

// Функция-помощник для инициализации хранилища и создания/очистки таблицы в памяти

func newTestStore(t *testing.T) *ParcelStore {

	// Подключаемся к тестовой базе данных в памяти

	db, err := sql.Open("sqlite", "file::memory:?_foreign_keys=on")

	if err != nil {

		t.Fatalf("Не удалось подключиться к базе данных: %v", err)

	}

	// Создаем таблицу parcel (используем функцию из main.go)

	if err := createTable(db); err != nil {

		t.Fatalf("Не удалось создать таблицу: %v", err)

	}

	// Очищаем таблицу перед началом теста

	if err := clearTable(db); err != nil {

		t.Fatalf("Не удалось очистить таблицу: %v", err)

	}

	return NewParcelStore(db)

}

// Проверяет функции Add и Get

func TestAddGet(t *testing.T) {

	store := newTestStore(t)

	defer store.db.Close()

	// 1. Подготовка данных

	parcel := Parcel{

		Client: 1001,

		Address: "Москва, ул. Тверская, 1",
	}

	// 2. Добавление

	number, err := store.Add(parcel)

	if err != nil {

		t.Errorf("Ошибка при добавлении посылки: %v", err)

	}

	// 3. Получение

	p, err := store.Get(number)

	if err != nil {

		t.Fatalf("Ошибка при получении посылки по ID %d: %v", number, err)

	}

	// 4. Проверки

	if p.Number != number {

		t.Errorf("Ожидался номер %d, получен %d", number, p.Number)

	}

	if p.Status != ParcelStatusRegistered {

		t.Errorf("Ожидался статус '%s', получен '%s'", ParcelStatusRegistered, p.Status)

	}

	if p.Address != parcel.Address {

		t.Errorf("Ожидался адрес '%s', получен '%s'", parcel.Address, p.Address)

	}

	if p.Client != parcel.Client {

		t.Errorf("Ожидался клиент ID %d, получен %d", parcel.Client, p.Client)

	}

	// Проверка формата даты

	if _, err := time.Parse("2006-01-02 15:04:05", p.CreatedAt); err != nil {

		t.Errorf("Неверный формат даты CreatedAt: %s", p.CreatedAt)

	}

}

// Проверяет функцию SetStatus

func TestSetStatus(t *testing.T) {

	store := newTestStore(t)

	defer store.db.Close()

	// 1. Подготовка: Добавляем посылку

	number, _ := store.Add(Parcel{Client: 1, Address: "Адрес"})

	// 2. Изменение статуса

	newStatus := ParcelStatusSent

	err := store.SetStatus(number, newStatus)

	if err != nil {

		t.Fatalf("Ошибка при изменении статуса: %v", err)

	}

	// 3. Проверка результата

	p, _ := store.Get(number)

	if p.Status != newStatus {

		t.Errorf("Ожидался статус '%s', получен '%s'", newStatus, p.Status)

	}

	// 4. Проверка ошибки: несуществующая посылка

	err = store.SetStatus(9999, newStatus)

	if err == nil || err != sql.ErrNoRows {

		t.Errorf("Ожидалась ошибка sql.ErrNoRows для несуществующей посылки, получено: %v", err)

	}

}

// Проверяет функцию SetAddress

func TestSetAddress(t *testing.T) {

	store := newTestStore(t)

	defer store.db.Close()

	// 1. Подготовка: Посылка в статусе "registered"

	number, _ := store.Add(Parcel{Client: 1, Address: "Старый адрес"})

	newAddress := "Новый адрес доставки"

	// 2. Успешное изменение адреса

	err := store.SetAddress(number, newAddress)

	if err != nil {

		t.Fatalf("Ошибка при изменении адреса: %v", err)

	}

	// 3. Проверка адреса

	p, _ := store.Get(number)

	if p.Address != newAddress {

		t.Errorf("Ожидался адрес '%s', получен '%s'", newAddress, p.Address)

	}

	// 4. Проверка ограничения: попытка изменить адрес, когда статус НЕ "registered"

	store.SetStatus(number, ParcelStatusSent)

	err = store.SetAddress(number, "Адрес после отправки")

	if err == nil || err != sql.ErrNoRows {

		t.Errorf("Ожидалась ошибка sql.ErrNoRows при изменении адреса для статуса 'sent', получено: %v", err)

	}

}

// Проверяет функцию Delete

func TestDelete(t *testing.T) {

	store := newTestStore(t)

	defer store.db.Close()

	// 1. Подготовка: 1. Посылка в "registered", 2. Посылка в "sent"

	number1, _ := store.Add(Parcel{Client: 1, Address: "Адрес 1"})

	number2, _ := store.Add(Parcel{Client: 2, Address: "Адрес 2"})

	store.SetStatus(number2, ParcelStatusSent)

	// 2. Успешное удаление

	err := store.Delete(number1)

	if err != nil {

		t.Fatalf("Ошибка при удалении посылки в статусе 'registered': %v", err)

	}

	// 3. Проверка: Попытка получить удаленную посылку

	_, err = store.Get(number1)

	if err == nil || err != sql.ErrNoRows {

		t.Errorf("Ожидалась ошибка sql.ErrNoRows, но посылка №%d не удалена, получено: %v", number1, err)

	}

	// 4. Проверка ограничения: попытка удалить посылку в статусе "sent"

	err = store.Delete(number2)

	if err == nil || err != sql.ErrNoRows {

		t.Errorf("Ожидалась ошибка sql.ErrNoRows при удалении посылки в статусе 'sent', получено: %v", err)

	}

}

// Проверяет функцию GetByClient

func TestGetByClient(t *testing.T) {

	store := newTestStore(t)

	defer store.db.Close()

	// 1. Подготовка: Добавляем посылки

	client1ID := 101

	client2ID := 102

	store.Add(Parcel{Client: client1ID, Address: "Адрес А"})

	store.Add(Parcel{Client: client1ID, Address: "Адрес Б"})

	store.Add(Parcel{Client: client2ID, Address: "Адрес В"})

	// 2. Получение списка для client1ID

	parcels1, err := store.GetByClient(client1ID)

	if err != nil {

		t.Fatalf("Ошибка при получении посылок клиента %d: %v", client1ID, err)

	}

	// 3. Проверка количества

	if len(parcels1) != 2 {

		t.Errorf("Ожидалось 2 посылки, получено %d", len(parcels1))

	}

	// 4. Проверка: клиент без посылок

	parcelsEmpty, _ := store.GetByClient(9999)

	if len(parcelsEmpty) != 0 {

		t.Errorf("Ожидался пустой список для несуществующего клиента")

	}

}
