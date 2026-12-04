package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

const dbFile = "db.json"

// СУЩНОСТЬ 1: Клиент
type Client struct {
	TelegramID int64  `json:"telegram_id"`
	Name       string `json:"name"`
	Phone      string `json:"phone"`
	Role       string `json:"role"` // "admin" или "client"
}

// СУЩНОСТЬ 2: Абонемент
type Membership struct {
	ID     int    `json:"id"`
	Owner  string `json:"owner"` // имя клиента
	Months int    `json:"months"`
	Price  int    `json:"price"`
	Active bool   `json:"active"`
}

// Механизм манипуляции: запись на тренировку
type Booking struct {
	ID      int    `json:"id"`
	Client  string `json:"client"`
	Trainer string `json:"trainer"`
	Time    string `json:"time"`
}

type DB struct {
	Memberships    []Membership `json:"memberships"`
	Clients        []Client     `json:"clients"`
	Bookings       []Booking    `json:"bookings"`
	NextMembership int          `json:"next_membership"`
	NextBooking    int          `json:"next_booking"`
}

// Шаги диалога
const (
	stepNone      = ""
	stepRegName   = "reg_name"
	stepRegPhone  = "reg_phone"
	stepAddName   = "add_name"
	stepAddMonths = "add_months"
	stepAddPrice  = "add_price"
	stepUpdPrice  = "upd_price"
	stepBookTime  = "book_time"
)

type dialog struct {
	Step    string
	Name    string
	Phone   string
	Months  int
	Price   int
	UpdID   int
	Trainer string
}

var db DB
var adminID int64
var dialogs = make(map[int64]*dialog)

// Готовые тарифы для покупки клиентом
var tariffs = map[int]struct {
	Months int
	Price  int
}{
	1: {Months: 1, Price: 3000},
	2: {Months: 3, Price: 8000},
	3: {Months: 6, Price: 14000},
	4: {Months: 12, Price: 25000},
}

var trainers = []string{"Алексей", "Мария", "Дмитрий"}

func loadDB() {
	data, err := os.ReadFile(dbFile)
	if err != nil || json.Unmarshal(data, &db) != nil {
		fmt.Println("Создаю тестовую базу...")
		db = DB{
			Memberships: []Membership{
				{ID: 1, Owner: "Иван Петров", Months: 1, Price: 3000, Active: true},
				{ID: 2, Owner: "Мария Сидорова", Months: 3, Price: 8000, Active: true},
				{ID: 3, Owner: "Алексей Волков", Months: 6, Price: 14000, Active: true},
				{ID: 4, Owner: "Елена Козлова", Months: 12, Price: 25000, Active: true},
				{ID: 5, Owner: "Дмитрий Орлов", Months: 1, Price: 3200, Active: false},
				{ID: 6, Owner: "Ольга Федорова", Months: 3, Price: 8500, Active: true},
			},
			NextMembership: 7,
			NextBooking:    1,
		}
		saveDB()
		return
	}
	if db.NextMembership == 0 {
		db.NextMembership = 1
	}
	if db.NextBooking == 0 {
		db.NextBooking = 1
	}
}

func saveDB() {
	data, err := json.MarshalIndent(db, "", "  ")
	if err != nil {
		fmt.Println("Ошибка сохранения:", err)
		return
	}
	if err := os.WriteFile(dbFile, data, 0644); err != nil {
		fmt.Println("Ошибка записи файла:", err)
	}
}

func findClient(id int64) *Client {
	for i := range db.Clients {
		if db.Clients[i].TelegramID == id {
			return &db.Clients[i]
		}
	}
	return nil
}

func sendMsg(bot *tgbotapi.BotAPI, chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	if _, err := bot.Send(msg); err != nil {
		fmt.Println("Ошибка отправки:", err)
	}
}

// Меню на кнопках
func sendMenu(bot *tgbotapi.BotAPI, chatID int64, text string, rows ...[]tgbotapi.InlineKeyboardButton) {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(rows...)
	if _, err := bot.Send(msg); err != nil {
		fmt.Println("Ошибка отправки:", err)
	}
}

func adminMenu(bot *tgbotapi.BotAPI, chatID int64) {
	sendMenu(bot, chatID, "Панель администратора:",
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("📋 Все абонементы", "m_list")),
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("➕ Добавить абонемент", "m_add")),
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("👥 Клиенты", "c_list")),
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("🗓 Все записи", "b_list")),
	)
}

func clientMenu(bot *tgbotapi.BotAPI, chatID int64) {
	sendMenu(bot, chatID, "Главное меню:",
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("💳 Купить абонемент", "buy_menu")),
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("📄 Мои абонементы", "my_m")),
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("🏋️ Записаться на тренировку", "book_menu")),
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("🗓 Мои записи", "my_b")),
	)
}

func fmtMembership(m Membership) string {
	status := "Активен"
	if !m.Active {
		status = "Истёк"
	}
	return fmt.Sprintf("ID: %d | %s | %d мес. | %d руб. | %s", m.ID, m.Owner, m.Months, m.Price, status)
}

func startRegistration(d *dialog) {
	d.Step = stepRegName
}

// Обработка кнопок
func handleCallback(bot *tgbotapi.BotAPI, chatID, userID int64, data string) {
	client := findClient(userID)
	isAdmin := chatID == adminID

	switch {
	case isAdmin && data == "m_list":
		if len(db.Memberships) == 0 {
			sendMsg(bot, chatID, "Абонементов нет.")
			return
		}
		var sb strings.Builder
		for _, m := range db.Memberships {
			sb.WriteString(fmtMembership(m) + "\n")
		}
		sendMsg(bot, chatID, sb.String())

	case isAdmin && data == "m_add":
		dialogs[chatID] = &dialog{Step: stepAddName}
		sendMsg(bot, chatID, "Напиши имя владельца абонемента:")

	case isAdmin && data == "c_list":
		if len(db.Clients) == 0 {
			sendMsg(bot, chatID, "Клиентов нет.")
			return
		}
		var sb strings.Builder
		for _, c := range db.Clients {
			sb.WriteString(fmt.Sprintf("ID: %d | %s | тел. %s | %s\n", c.TelegramID, c.Name, c.Phone, c.Role))
		}
		sendMsg(bot, chatID, sb.String())

	case isAdmin && data == "b_list":
		if len(db.Bookings) == 0 {
			sendMsg(bot, chatID, "Записей нет.")
			return
		}
		var sb strings.Builder
		for _, b := range db.Bookings {
			sb.WriteString(fmt.Sprintf("ID: %d | %s | тренер %s | %s\n", b.ID, b.Client, b.Trainer, b.Time))
		}
		sendMsg(bot, chatID, sb.String())

	case data == "buy_menu":
		if client == nil {
			sendMsg(bot, chatID, "Сначала зарегистрируйся: /start")
			return
		}
		sendMenu(bot, chatID, "Выбери тариф:",
			tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData("1 мес — 3000", "buy_1"),
				tgbotapi.NewInlineKeyboardButtonData("3 мес — 8000", "buy_2"),
			),
			tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData("6 мес — 14000", "buy_3"),
				tgbotapi.NewInlineKeyboardButtonData("12 мес — 25000", "buy_4"),
			),
		)

	case strings.HasPrefix(data, "buy_"):
		if client == nil {
			sendMsg(bot, chatID, "Сначала зарегистрируйся: /start")
			return
		}
		n, _ := strconv.Atoi(data[4:])
		t := tariffs[n]
		m := Membership{ID: db.NextMembership, Owner: client.Name, Months: t.Months, Price: t.Price, Active: true}
		db.Memberships = append(db.Memberships, m)
		db.NextMembership++
		saveDB()
		sendMsg(bot, chatID, "✅ Абонемент куплен!\n"+fmtMembership(m))

	case data == "my_m":
		if client == nil {
			sendMsg(bot, chatID, "Сначала зарегистрируйся: /start")
			return
		}
		var sb strings.Builder
		for _, m := range db.Memberships {
			if strings.EqualFold(m.Owner, client.Name) {
				sb.WriteString(fmtMembership(m) + "\n")
			}
		}
		if sb.Len() == 0 {
			sendMsg(bot, chatID, "У тебя нет абонементов.")
		} else {
			sendMsg(bot, chatID, sb.String())
		}

	case data == "book_menu":
		if client == nil {
			sendMsg(bot, chatID, "Сначала зарегистрируйся: /start")
			return
		}
		var rows [][]tgbotapi.InlineKeyboardButton
		for i, t := range trainers {
			rows = append(rows, tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData(t, fmt.Sprintf("book_%d", i)),
			))
		}
		sendMenu(bot, chatID, "Выбери тренера:", rows...)

	case strings.HasPrefix(data, "book_"):
		if client == nil {
			sendMsg(bot, chatID, "Сначала зарегистрируйся: /start")
			return
		}
		idx, _ := strconv.Atoi(data[5:])
		if idx >= len(trainers) {
			return
		}
		dialogs[chatID] = &dialog{Step: stepBookTime, Trainer: trainers[idx]}
		sendMsg(bot, chatID, "Тренер: "+trainers[idx]+". Напиши дату и время (например: 05.12 18:00):")

	case data == "my_b":
		if client == nil {
			sendMsg(bot, chatID, "Сначала зарегистрируйся: /start")
			return
		}
		var sb strings.Builder
		for _, b := range db.Bookings {
			if strings.EqualFold(b.Client, client.Name) {
				sb.WriteString(fmt.Sprintf("ID: %d | тренер %s | %s\n", b.ID, b.Trainer, b.Time))
			}
		}
		if sb.Len() == 0 {
			sendMsg(bot, chatID, "У тебя нет записей.")
		} else {
			sendMsg(bot, chatID, sb.String())
		}
	}
}

// Обработка текстовых сообщений
func handleMessage(bot *tgbotapi.BotAPI, chatID, userID int64, text string) {
	d := dialogs[chatID]
	client := findClient(userID)
	isAdmin := chatID == adminID

	// Во время диалога команда /start отменяет диалог
	if strings.HasPrefix(text, "/") {
		delete(dialogs, chatID)
		d = nil
	}

	// --- Шаги диалога ---
	if d != nil {
		switch d.Step {

		case stepRegName:
			if text == "" {
				sendMsg(bot, chatID, "Имя не может быть пустым. Напиши имя:")
				return
			}
			d.Name = text
			d.Step = stepRegPhone
			sendMsg(bot, chatID, "Приятно познакомиться, "+text+"! Теперь напиши свой телефон:")
			return

		case stepRegPhone:
			if text == "" {
				sendMsg(bot, chatID, "Телефон не может быть пустым. Напиши телефон:")
				return
			}
			role := "client"
			if isAdmin {
				role = "admin"
			}
			c := Client{TelegramID: userID, Name: d.Name, Phone: text, Role: role}
			db.Clients = append(db.Clients, c)
			saveDB()
			delete(dialogs, chatID)
			sendMsg(bot, chatID, "✅ Регистрация завершена! Ты вошёл как "+role+".")
			if isAdmin {
				adminMenu(bot, chatID)
			} else {
				clientMenu(bot, chatID)
			}
			return

		case stepAddName:
			d.Name = text
			d.Step = stepAddMonths
			sendMsg(bot, chatID, "Теперь напиши количество месяцев (число):")
			return

		case stepAddMonths:
			months, err := strconv.Atoi(text)
			if err != nil {
				sendMsg(bot, chatID, "Это не число. Напиши количество месяцев:")
				return
			}
			d.Months = months
			d.Step = stepAddPrice
			sendMsg(bot, chatID, "Теперь напиши цену (число):")
			return

		case stepAddPrice:
			price, err := strconv.Atoi(text)
			if err != nil {
				sendMsg(bot, chatID, "Это не число. Напиши цену:")
				return
			}
			m := Membership{ID: db.NextMembership, Owner: d.Name, Months: d.Months, Price: price, Active: true}
			db.Memberships = append(db.Memberships, m)
			db.NextMembership++
			saveDB()
			delete(dialogs, chatID)
			sendMsg(bot, chatID, "✅ Абонемент добавлен!\n"+fmtMembership(m))
			return

		case stepUpdPrice:
			price, err := strconv.Atoi(text)
			if err != nil {
				sendMsg(bot, chatID, "Это не число. Напиши новую цену:")
				return
			}
			for i := range db.Memberships {
				if db.Memberships[i].ID == d.UpdID {
					db.Memberships[i].Price = price
					saveDB()
					delete(dialogs, chatID)
					sendMsg(bot, chatID, "✅ Цена обновлена!\n"+fmtMembership(db.Memberships[i]))
					return
				}
			}
			delete(dialogs, chatID)
			sendMsg(bot, chatID, "Абонемент с таким ID не найден.")
			return

		case stepBookTime:
			b := Booking{ID: db.NextBooking, Client: client.Name, Trainer: d.Trainer, Time: text}
			db.Bookings = append(db.Bookings, b)
			db.NextBooking++
			saveDB()
			delete(dialogs, chatID)
			sendMsg(bot, chatID, fmt.Sprintf("✅ Записан на тренировку!\nТренер: %s\nВремя: %s", b.Trainer, b.Time))
			return
		}
	}

	// --- Команды ---
	switch {
	case text == "/start":
		if isAdmin {
			if client == nil {
				dialogs[chatID] = &dialog{Step: stepRegName}
				sendMsg(bot, chatID, "Привет, админ! Давай оформим профиль. Напиши своё имя:")
				return
			}
			adminMenu(bot, chatID)
			return
		}
		if client == nil {
			dialogs[chatID] = &dialog{Step: stepRegName}
			sendMsg(bot, chatID, "Привет! Это бот тренажёрного зала. Давай зарегистрируем тебя. Напиши своё имя:")
			return
		}
		clientMenu(bot, chatID)

	case text == "/menu":
		if isAdmin {
			adminMenu(bot, chatID)
		} else if client != nil {
			clientMenu(bot, chatID)
		} else {
			sendMsg(bot, chatID, "Сначала /start")
		}

	case text == "/id":
		sendMsg(bot, chatID, fmt.Sprintf("Твой ID: %d (если ты админ — укажи его в ADMIN_ID)", userID))

	case isAdmin && text == "/list":
		for _, m := range db.Memberships {
			sendMsg(bot, chatID, fmtMembership(m))
		}

	case isAdmin && strings.HasPrefix(text, "/delete "):
		id, err := strconv.Atoi(strings.TrimSpace(text[8:]))
		if err != nil {
			sendMsg(bot, chatID, "Формат: /delete 3")
			return
		}
		for i := range db.Memberships {
			if db.Memberships[i].ID == id {
				db.Memberships = append(db.Memberships[:i], db.Memberships[i+1:]...)
				saveDB()
				sendMsg(bot, chatID, "✅ Абонемент удалён.")
				return
			}
		}
		sendMsg(bot, chatID, "Абонемент не найден.")

	case isAdmin && strings.HasPrefix(text, "/update "):
		id, err := strconv.Atoi(strings.TrimSpace(text[8:]))
		if err != nil {
			sendMsg(bot, chatID, "Формат: /update 3")
			return
		}
		for i := range db.Memberships {
			if db.Memberships[i].ID == id {
				dialogs[chatID] = &dialog{Step: stepUpdPrice, UpdID: id}
				sendMsg(bot, chatID, fmt.Sprintf("Абонемент ID %d. Напиши новую цену:", id))
				return
			}
		}
		sendMsg(bot, chatID, "Абонемент не найден.")

	case isAdmin && text == "/clients":
		handleCallback(bot, chatID, userID, "c_list")

	case isAdmin && text == "/bookings":
		handleCallback(bot, chatID, userID, "b_list")

	default:
		sendMsg(bot, chatID, "Не понял. Напиши /start для меню.")
	}
}

func handleTelegramUpdate(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	if update.CallbackQuery != nil {
		q := update.CallbackQuery
		cb := tgbotapi.NewCallback(q.ID, "")
		if _, err := bot.Request(cb); err != nil {
			fmt.Println("Ошибка callback:", err)
		}
		handleCallback(bot, q.Message.Chat.ID, q.From.ID, q.Data)
		return
	}
	if update.Message == nil {
		return
	}
	chatID := update.Message.Chat.ID
	text := strings.TrimSpace(update.Message.Text)
	if text == "" {
		return
	}
	handleMessage(bot, chatID, update.Message.From.ID, text)
}

func main() {
	loadDB()

	adminID, _ = strconv.ParseInt(os.Getenv("ADMIN_ID"), 10, 64)

	token := os.Getenv("TELEGRAM_TOKEN")
	if token == "" {
		fmt.Println("Токен не задан. Выполни:")
		fmt.Println(`$env:TELEGRAM_TOKEN="твой_токен"`)
		fmt.Println("Если ты админ, также задай: $env:ADMIN_ID=\"твой_telegram_id\" (узнать: /id в боте)")
		return
	}

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		fmt.Println("Ошибка создания бота:", err)
		return
	}
	fmt.Printf("Бот @%s запущен и ждёт сообщений...\n", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		handleTelegramUpdate(bot, update)
	}
}
