package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

var sqlDB *sql.DB


func initDB() {
	var err error
	sqlDB, err = sql.Open("sqlite", "gym.db")
	if err != nil {
		fmt.Println("Ошибка открытия базы:", err)
		return
	}

	schema := `
	CREATE TABLE IF NOT EXISTS clients (
		telegram_id INTEGER PRIMARY KEY,
		name        TEXT NOT NULL,
		phone       TEXT NOT NULL,
		role        TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS trainers (
		id   INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS memberships (
		id     INTEGER PRIMARY KEY AUTOINCREMENT,
		owner  TEXT NOT NULL,
		months INTEGER NOT NULL,
		price  INTEGER NOT NULL,
		active INTEGER NOT NULL DEFAULT 1
	);
	CREATE TABLE IF NOT EXISTS bookings (
		id      INTEGER PRIMARY KEY AUTOINCREMENT,
		client  TEXT NOT NULL,
		trainer TEXT NOT NULL,
		time    TEXT NOT NULL
	);`
	if _, err := sqlDB.Exec(schema); err != nil {
		fmt.Println("Ошибка создания таблиц:", err)
		return
	}


	var count int
	_ = sqlDB.QueryRow("SELECT COUNT(*) FROM trainers").Scan(&count)
	if count == 0 {
		for _, n := range []string{"Дмитрий Смирнов", "Анна Кузнецова", "Сергей Орлов"} {
			dbAddTrainer(n)
		}
	}
	fmt.Println("База данных готова")
}

//Клиенты

func dbGetClient(id int64) *Client {
	row := sqlDB.QueryRow("SELECT telegram_id, name, phone, role FROM clients WHERE telegram_id = ?", id)
	c := &Client{}
	if err := row.Scan(&c.TelegramID, &c.Name, &c.Phone, &c.Role); err != nil {
		return nil
	}
	return c
}

func dbAddClient(c Client) {
	if _, err := sqlDB.Exec("INSERT INTO clients (telegram_id, name, phone, role) VALUES (?, ?, ?, ?)",
		c.TelegramID, c.Name, c.Phone, c.Role); err != nil {
		fmt.Println("Ошибка добавления клиента:", err)
	}
}

func dbListClients() []Client {
	rows, err := sqlDB.Query("SELECT telegram_id, name, phone, role FROM clients")
	if err != nil {
		fmt.Println("Ошибка чтения клиентов:", err)
		return nil
	}
	defer rows.Close()
	var out []Client
	for rows.Next() {
		var c Client
		if err := rows.Scan(&c.TelegramID, &c.Name, &c.Phone, &c.Role); err == nil {
			out = append(out, c)
		}
	}
	return out
}

//Абонементы

func dbListMemberships() []Membership {
	rows, err := sqlDB.Query("SELECT id, owner, months, price, active FROM memberships")
	if err != nil {
		fmt.Println("Ошибка чтения абонементов:", err)
		return nil
	}
	defer rows.Close()
	var out []Membership
	for rows.Next() {
		var m Membership
		var act int
		if err := rows.Scan(&m.ID, &m.Owner, &m.Months, &m.Price, &act); err == nil {
			m.Active = act == 1
			out = append(out, m)
		}
	}
	return out
}

func dbListMembershipsByOwner(owner string) []Membership {
	var out []Membership
	for _, m := range dbListMemberships() {
		if m.Owner == owner {
			out = append(out, m)
		}
	}
	return out
}

func dbGetMembership(id int) (Membership, bool) {
	for _, m := range dbListMemberships() {
		if m.ID == id {
			return m, true
		}
	}
	return Membership{}, false
}

func dbAddMembership(owner string, months, price int) Membership {
	res, err := sqlDB.Exec("INSERT INTO memberships (owner, months, price, active) VALUES (?, ?, ?, 1)",
		owner, months, price)
	if err != nil {
		fmt.Println("Ошибка добавления абонемента:", err)
		return Membership{}
	}
	id, _ := res.LastInsertId()
	return Membership{ID: int(id), Owner: owner, Months: months, Price: price, Active: true}
}

func dbUpdateMembershipPrice(id, price int) bool {
	res, err := sqlDB.Exec("UPDATE memberships SET price = ? WHERE id = ?", price, id)
	if err != nil {
		fmt.Println("Ошибка обновления цены:", err)
		return false
	}
	n, _ := res.RowsAffected()
	return n > 0
}

func dbDeleteMembership(id int) bool {
	res, err := sqlDB.Exec("DELETE FROM memberships WHERE id = ?", id)
	if err != nil {
		fmt.Println("Ошибка удаления абонемента:", err)
		return false
	}
	n, _ := res.RowsAffected()
	return n > 0
}

// Тренеры

func dbListTrainers() []Trainer {
	rows, err := sqlDB.Query("SELECT id, name FROM trainers")
	if err != nil {
		fmt.Println("Ошибка чтения тренеров:", err)
		return nil
	}
	defer rows.Close()
	var out []Trainer
	for rows.Next() {
		var t Trainer
		if err := rows.Scan(&t.ID, &t.Name); err == nil {
			out = append(out, t)
		}
	}
	return out
}

func dbAddTrainer(name string) Trainer {
	res, err := sqlDB.Exec("INSERT INTO trainers (name) VALUES (?)", name)
	if err != nil {
		fmt.Println("Ошибка добавления тренера:", err)
		return Trainer{}
	}
	id, _ := res.LastInsertId()
	return Trainer{ID: int(id), Name: name}
}



func dbListBookings() []Booking {
	rows, err := sqlDB.Query("SELECT id, client, trainer, time FROM bookings")
	if err != nil {
		fmt.Println("Ошибка чтения записей:", err)
		return nil
	}
	defer rows.Close()
	var out []Booking
	for rows.Next() {
		var b Booking
		if err := rows.Scan(&b.ID, &b.Client, &b.Trainer, &b.Time); err == nil {
			out = append(out, b)
		}
	}
	return out
}

func dbListBookingsByClient(client string) []Booking {
	var out []Booking
	for _, b := range dbListBookings() {
		if b.Client == client {
			out = append(out, b)
		}
	}
	return out
}

func dbAddBooking(client, trainer, time string) Booking {
	res, err := sqlDB.Exec("INSERT INTO bookings (client, trainer, time) VALUES (?, ?, ?)",
		client, trainer, time)
	if err != nil {
		fmt.Println("Ошибка добавления записи:", err)
		return Booking{}
	}
	id, _ := res.LastInsertId()
	return Booking{ID: int(id), Client: client, Trainer: trainer, Time: time}
}
