package main

// Client — зарегистрированный пользователь бота
type Client struct {
	TelegramID int64
	Name       string
	Phone      string
	Role       string // "client" или "admin"
}

// Membership — абонемент
type Membership struct {
	ID     int
	Owner  string
	Months int
	Price  int
	Active bool
}

// Booking — запись на тренировку
type Booking struct {
	ID      int
	Client  string
	Trainer string
	Time    string
}

// Trainer — тренер
type Trainer struct {
	ID   int
	Name string
}

// Tariff — тариф абонемента
type Tariff struct {
	Months int
	Price  int
}

const (
	stepRegName    = "reg_name"    // просим имя при регистрации
	stepRegPhone   = "reg_phone"   // просим телефон при регистрации
	stepAddName    = "add_name"    // админ: имя владельца абонемента
	stepAddMonths  = "add_months"  // админ: количество месяцев
	stepAddPrice   = "add_price"   // админ: цена
	stepUpdPrice   = "upd_price"   // админ: новая цена абонемента
	stepAddTrainer = "add_trainer" // админ: имя нового тренера
	stepBookTime   = "book_time"   // клиент: дата и время тренировки
)

type dialog struct {
	Step    string
	Name    string
	Months  int
	Trainer string
	UpdID   int
}

var dialogs = make(map[int64]*dialog)

// tariffs — доступные тарифы абонементов
var tariffs = map[int]Tariff{
	1: {Months: 1, Price: 3000},
	2: {Months: 3, Price: 8000},
	3: {Months: 6, Price: 14000},
	4: {Months: 12, Price: 25000},
}

var adminID int64
