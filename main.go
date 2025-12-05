package main

import (
	"database/sql"

	"fmt"

	"log"

	"time"

	_ "modernc.org/sqlite"
)

// printParcel выводит информацию о посылке

func printParcel(p Parcel) {

	fmt.Printf("Посылка №%d (клиент %d, адрес: %s, статус: %s, создана: %s)\n",

		p.Number, p.Client, p.Address, p.Status, p.CreatedAt)

}

// Демонстрация работы сервиса

func testApp(store *ParcelStore) {

	fmt.Println("--- Запуск демонстрации сервиса ---")

	// 1. Регистрация новой посылки

	fmt.Println("\n1. Регистрация посылки для клиента 101...")

	p1 := Parcel{Client: 101, Address: "Москва, ул. Пушкина, 10"}

	number, err := store.Add(p1)

	if err != nil {

		log.Println("Ошибка Add:", err)

		return

	}

	fmt.Printf("Посылка №%d зарегистрирована.\n", number)

	// 2. Получение информации о посылке

	fmt.Println("\n2. Получение посылки №", number)

	parcel, err := store.Get(number)

	if err != nil {

		log.Println("Ошибка Get:", err)

		return

	}

	printParcel(parcel)

	// 3. Изменение адреса (доступно, т.к. статус "registered")

	newAddress := "Санкт-Петербург, Невский пр-т, 20"

	fmt.Println("\n3. Изменение адреса посылки №", number)

	// Обратите внимание, что мы проверяем, что SetAddress вернул ошибку,

	// но продолжаем работу, если это не критическая ошибка, а sql.ErrNoRows

	// (в данном случае это не должно произойти, так как статус 'registered')

	if err := store.SetAddress(number, newAddress); err != nil && err != sql.ErrNoRows {

		log.Println("Ошибка SetAddress:", err)

		return

	} else if err == sql.ErrNoRows {

		fmt.Println("   -> Ошибка: Не удалось изменить адрес (статус не 'registered' или посылка не найдена)")

	}

	parcel, _ = store.Get(number)

	fmt.Printf("Адрес изменен на: %s\n", parcel.Address)

	// 4. Изменение статуса

	fmt.Println("\n4. Изменение статуса на 'sent'")

	if err := store.SetStatus(number, ParcelStatusSent); err != nil {

		log.Println("Ошибка SetStatus:", err)

		return

	}

	parcel, _ = store.Get(number)

	fmt.Printf("Статус изменен на: %s\n", parcel.Status)

	// 5. Попытка изменить адрес после отправки (должна быть ошибка)

	fmt.Println("\n5. Попытка изменить адрес после отправки (должна быть ошибка)")

	err = store.SetAddress(number, "Куда-то еще")

	if err != sql.ErrNoRows {

		fmt.Println("   -> Ошибка: Неожиданно удалось изменить адрес!")

	} else {

		fmt.Println("   -> Ожидаемое поведение: не удалось обновить (sql.ErrNoRows)")

	}

	// 6. Получение списка посылок клиента 101

	fmt.Println("\n6. Получение списка посылок клиента 101")

	parcels, err := store.GetByClient(101)

	if err != nil {

		log.Println("Ошибка GetByClient:", err)

		return

	}

	for i, p := range parcels {

		fmt.Printf("    Посылка %d: ", i+1)

		printParcel(p)

	}

	// 7. Удаление посылки (нужна новая, т.к. старая уже "sent")

	p2 := Parcel{Client: 102, Address: "Удаляемый адрес"}

	// Немного задержимся, чтобы created_at был разным для наглядности

	time.Sleep(time.Millisecond * 100)

	number2, _ := store.Add(p2)

	fmt.Printf("\n7. Удаление посылки №%d (статус 'registered')...", number2)

	if err := store.Delete(number2); err != nil {

		log.Println("Ошибка Delete:", err)

	} else {

		fmt.Println("Успешно удалена.")

	}

	// Проверка удаления

	_, err = store.Get(number2)

	if err == sql.ErrNoRows {

		fmt.Println("   -> Проверка: посылка не найдена в БД.")

	}

}

func main() {

	// 1. Настройка подключения к БД

	db, err := sql.Open("sqlite", "tracker.db")

	if err != nil {

		log.Fatal("Ошибка подключения к БД:", err)

	}

	defer db.Close()

	// 2. Убедимся, что таблица существует (createTable определена в parcel.go)

	if err := createTable(db); err != nil {

		log.Fatal("Ошибка создания таблицы:", err)

	}

	// 3. Создаем сервис

	store := NewParcelStore(db)

	// 4. Запуск демонстрационной функциональности

	testApp(store)

}
