package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Файл, в котором хранится вся база
const dbFile = "db.json"

// Клиент: кто им является, определяется по Telegram ID
type Client struct {
	TelegramID int64  `json:"telegram_id"`
	Name       string `json:"name"`
	Phone      string `json:"phone"`
	Role       string `json:"role"` // админ или обычный клиент
}

// Абонемент: что купил клиент и на какой срок
type Membership struct {
	ID     int    `json:"id"`
	Owner  string `json:"owner"` // имя клиента, который купил
	Months int    `json:"months"`
	Price  int    `json:"price"`
	Active bool   `json:"active"` // действует или уже истёк
}

// Запись на тренировку: кто, к какому тренеру и когда
type Booking struct {
	ID      int    `json:"id"`
	Client  string `json:"client"`
	Trainer string `json:"trainer"`
	Time    string `json:"time"`
}

// Вся база целиком: списки + счётчики для выдачи новых ID
type DB struct {
	Memberships    []Membership `json:"memberships"`
	Clients        []Client     `json:"clients"`
	Bookings       []Booking    `json:"bookings"`
	NextMembership int          `json:"next_membership"` // какой ID выдать следующему абонементу
	NextBooking    int          `json:"next_booking"`    // какой ID выдать следующей записи
}

// Названия шагов бота: бот по ним понимает, какой вопрос сейчас ждёт от человека
const (
	stepRegName   = "reg_name"   // ждём имя при регистрации
	stepRegPhone  = "reg_phone"  // ждём телефон при регистрации
	stepAddName   = "add_name"   // ждём имя владельца абонемента
	stepAddMonths = "add_months" // ждём количество месяцев
	stepAddPrice  = "add_price"  // ждём цену
	stepUpdPrice  = "upd_price"  // ждём новую цену для изменения
	stepBookTime  = "book_time"  // ждём дату и время тренировки
)

// Что человек начал вводить, но бот ещё не дождался конца
type dialog struct {
	Step    string // какой вопрос ждём
	Name    string
	Phone   string
	Months  int
	Price   int
	UpdID   int // ID абонемента, у которого меняем цену
	Trainer string
}

var db DB                             // база в памяти, сохраняется в db.json
var adminID int64                     // Telegram ID админа, берётся из переменной окружения
var dialogs = make(map[int64]*dialog) // незавершённые диалоги по каждому чату

// Готовые тарифы на выбор клиента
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

// Читает базу из файла. Если файла нет или он повреждён — создаёт тестовую базу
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
	// страховка: если счётчики потерялись, начинаем с единицы
	if db.NextMembership == 0 {
		db.NextMembership = 1
	}
	if db.NextBooking == 0 {
		db.NextBooking = 1
	}
}

// Сохраняет базу на диск в читаемом виде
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

// Ищет клиента по его Telegram ID. Если не нашёл — возвращает nil
func findClient(id int64) *Client {
	for i := range db.Clients {
		if db.Clients[i].TelegramID == id {
			return &db.Clients[i]
		}
	}
	return nil
}

// Отправить обычное текстовое сообщение
func sendMsg(bot *tgbotapi.BotAPI, chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	if _, err := bot.Send(msg); err != nil {
		fmt.Println("Ошибка отправки:", err)
	}
}

// Отправить сообщение с кнопками. rows — ряды кнопок, в каждой кнопке
// первый аргумент это надпись, второй — код, который придёт боту при нажатии
func sendMenu(bot *tgbotapi.BotAPI, chatID int64, text string, rows ...[]tgbotapi.InlineKeyboardButton) {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(rows...)
	if _, err := bot.Send(msg); err != nil {
		fmt.Println("Ошибка отправки:", err)
	}
}

// Меню для админа: просмотр всего и добавление
func adminMenu(bot *tgbotapi.BotAPI, chatID int64) {
	sendMenu(bot, chatID, "Панель администратора:",
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("📋 Все абонемents", "m_list")),
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("➕ Добавить абонемент", "m_add")),
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("👥 Клиенты", "c_list")),
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("🗓 Все записи", "b_list")),
	)
}

// Меню для обычного клиента
func clientMenu(bot *tgbotapi.BotAPI, chatID int64) {
	sendMenu(bot, chatID, "Главное меню:",
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("💳 Купить абонемент", "buy_menu")),
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("📄 Мои абонементы", "my_m")),
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("🏋️ Записаться на тренировку", "book_menu")),
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("🗓 Мои записи", "my_b")),
	)
}

// Приводит абонемент к строке вида "ID: 1 | Иван | 3 мес. | 8000 руб. | Активен"
func fmtMembership(m Membership) string {
	status := "Активен"
	if !m.Active {
		status = "Истёк"
	}
	return fmt.Sprintf("ID: %d | %s | %d мес. | %d руб. | %s", m.ID, m.Owner, m.Months, m.Price, status)
}

// Начинает регистрацию: первым вопросом идёт имя
func startRegistration(d *dialog) {
	d.Step = stepRegName
}

// Здесь разбираются все нажатия на кнопки
func handleCallback(bot *tgbotapi.BotAPI, chatID, userID int64, data string) {
	client := findClient(userID) // зарегистрирован ли нажавший
	isAdmin := chatID == adminID // админ определяется сравнением ID с ADMIN_ID

	switch {

	// показать все абонементы в базе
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

	// начать добавление абонемента с вопроса про имя
	case isAdmin && data == "m_add":
		dialogs[chatID] = &dialog{Step: stepAddName}
		sendMsg(bot, chatID, "Напиши имя владельца абонемента:")

	// список всех зарегистрированных клиентов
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

	// список всех записей на тренировки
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

	// меню выбора тарифа для покупки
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

	// куплен конкретный тариф: создаём абонемент и сохраняем в базу
	case strings.HasPrefix(data, "buy_"):
		if client == nil {
			sendMsg(bot, chatID, "Сначала зарегистрируйся: /start")
			return
		}
		n, _ := strconv.Atoi(data[4:]) // достаём номер тарифа из кода кнопки
		t := tariffs[n]
		m := Membership{ID: db.NextMembership, Owner: client.Name, Months: t.Months, Price: t.Price, Active: true}
		db.Memberships = append(db.Memberships, m)
		db.NextMembership++
		saveDB()
		sendMsg(bot, chatID, "✅ Абонемент куплен!\n"+fmtMembership(m))

	// показать абонементы именно этого клиента
	case data == "my_m":
		if client == nil {
			sendMsg(bot, chatID, "Сначала зарегистрируйся: /start")
			return
		}
		var sb strings.Builder
		for _, m := range db.Memberships {
			// сравниваем имена без учёта регистра, чтобы "иван" и "Иван" совпали
			if strings.EqualFold(m.Owner, client.Name) {
				sb.WriteString(fmtMembership(m) + "\n")
			}
		}
		if sb.Len() == 0 {
			sendMsg(bot, chatID, "У тебя нет абонементов.")
		} else {
			sendMsg(bot, chatID, sb.String())
		}

	// меню выбора тренера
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

	// выбран тренер — теперь просим дату и время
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

	// показать записи самого клиента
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

// Здесь разбираются обычные сообщения: сначала недописанные диалоги, потом команды
func handleMessage(bot *tgbotapi.BotAPI, chatID, userID int64, text string) {
	d := dialogs[chatID]
	client := findClient(userID)
	isAdmin := chatID == adminID

	// если человек отправил команду — текущий диалог сбрасываем и начинаем с чистого листа
	if strings.HasPrefix(text, "/") {
		delete(dialogs, chatID)
		d = nil
	}

	if d != nil {
		switch d.Step {

		// регистрация, вопрос про имя
		case stepRegName:
			if text == "" {
				sendMsg(bot, chatID, "Имя не может быть пустым. Напиши имя:")
				return
			}
			d.Name = text
			d.Step = stepRegPhone
			sendMsg(bot, chatID, "Приятно познакомиться, "+text+"! Теперь напиши свой телефон:")
			return

		// регистрация, вопрос про телефон. Роль определяем здесь:
		// если ID совпал с ADMIN_ID — записываем как админа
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

		// добавление абонемента: имя владельца
		case stepAddName:
			d.Name = text
			d.Step = stepAddMonths
			sendMsg(bot, chatID, "Теперь напиши количество месяцев (число):")
			return

		// добавление абонемента: месяцы, проверяем что это число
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

		// добавление абонемента: цена, после этого сохраняем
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

		// изменение цены у существующего абонемента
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

		// запись на тренировку: последнее слово — дата и время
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

	switch {

	// старт: регистрация для новых, меню для уже знакомых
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

	// показать меню заново
	case text == "/menu":
		if isAdmin {
			adminMenu(bot, chatID)
		} else if client != nil {
			clientMenu(bot, chatID)
		} else {
			sendMsg(bot, chatID, "Сначала /start")
		}

	// узнать свой Telegram ID (админу он нужен для ADMIN_ID)
	case text == "/id":
		sendMsg(bot, chatID, fmt.Sprintf("Твой ID: %d (если ты админ — укажи его в ADMIN_ID)", userID))

	// все абонементы текстом
	case isAdmin && text == "/list":
		for _, m := range db.Memberships {
			sendMsg(bot, chatID, fmtMembership(m))
		}

	// удалить абонемент по номеру, например /delete 3
	case isAdmin && strings.HasPrefix(text, "/delete "):
		id, err := strconv.Atoi(strings.TrimSpace(text[8:]))
		if err != nil {
			sendMsg(bot, chatID, "Формат: /delete 3")
			return
		}
		for i := range db.Memberships {
			if db.Memberships[i].ID == id {
				// вырезаем элемент из списка: склеиваем список до и после него
				db.Memberships = append(db.Memberships[:i], db.Memberships[i+1:]...)
				saveDB()
				sendMsg(bot, chatID, "✅ Абонемент удалён.")
				return
			}
		}
		sendMsg(bot, chatID, "Абонемент не найден.")

	// изменить цену абонемента, например /update 3 — потом бот спросит новую цену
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

	// то же самое, что кнопки "Клиенты" и "Все записи"
	case isAdmin && text == "/clients":
		handleCallback(bot, chatID, userID, "c_list")

	case isAdmin && text == "/bookings":
		handleCallback(bot, chatID, userID, "b_list")

	// всё остальное бот не понял
	default:
		sendMsg(bot, chatID, "Не понял. Напиши /start для меню.")
	}
}

// Первый уровень разбора: кнопка это или сообщение
func handleTelegramUpdate(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	// нажатие на кнопку
	if update.CallbackQuery != nil {
		q := update.CallbackQuery
		cb := tgbotapi.NewCallback(q.ID, "") // убираем "часики" на кнопке
		if _, err := bot.Request(cb); err != nil {
			fmt.Println("Ошибка callback:", err)
		}
		handleCallback(bot, q.Message.Chat.ID, q.From.ID, q.Data)
		return
	}
	// обычное сообщение: пустые (стикеры, фото) пропускаем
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

	// админа берём из переменной окружения: $env:ADMIN_ID="твой_id"
	adminID, _ = strconv.ParseInt(os.Getenv("ADMIN_ID"), 10, 64)

	// токен тоже из переменной окружения, без него работать не будет
	token := os.Getenv("TELEGRAM_TOKEN")
	if token == "" {
		fmt.Println("Токен не задан. Выполни:")
		fmt.Println(`$env:TELEGRAM_TOKEN="твой_токен"`)
		fmt.Println("Если ты админ, также задай: $env:ADMIN_ID=\"твой_telegram_id\" (узнать: /id в боте)")
		return
	}

	// подключаемся к Telegram
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		fmt.Println("Ошибка создания бота:", err)
		return
	}
	fmt.Printf("Бот @%s запущен и ждёт сообщений...\n", bot.Self.UserName)

	// получаем обновления от Telegram
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)

	// бесконечный цикл: каждое новое событие отправляем на разбор
	for update := range updates {
		handleTelegramUpdate(bot, update)
	}
}
