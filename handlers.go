package main

import (
	"fmt"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func handleTelegramUpdate(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	if update.CallbackQuery != nil {
		handleCallback(bot, update)
		return
	}
	if update.Message != nil {
		handleMessage(bot, update)
	}
}

func handleCallback(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	cb := update.CallbackQuery
	_, _ = bot.Request(tgbotapi.NewCallback(cb.ID, ""))

	chatID := cb.Message.Chat.ID
	data := cb.Data

	client := dbGetClient(chatID)
	isAdmin := chatID == adminID

	// Кнопки тарифов: buy_1..buy_4
	if strings.HasPrefix(data, "buy_") {
		if client == nil {
			sendMsg(bot, chatID, "Сначала зарегистрируйтесь: /start")
			return
		}
		n, _ := strconv.Atoi(data[4:])
		t, ok := tariffs[n]
		if !ok {
			sendMsg(bot, chatID, "Неизвестный тариф")
			return
		}
		m := dbAddMembership(client.Name, t.Months, t.Price)
		delete(dialogs, chatID)
		sendMsg(bot, chatID, "✅ Абонемент куплен!\n"+fmtMembership(m))
		clientMenu(bot, chatID)
		return
	}

	// Кнопки тренеров: book_0..book_N
	if strings.HasPrefix(data, "book_") {
		if client == nil {
			sendMsg(bot, chatID, "Сначала зарегистрируйтесь: /start")
			return
		}
		idx, err := strconv.Atoi(data[5:])
		trainers := dbListTrainers()
		if err != nil || idx >= len(trainers) {
			sendMsg(bot, chatID, "Тренер не найден")
			return
		}
		dialogs[chatID] = &dialog{Trainer: trainers[idx].Name, Step: stepBookTime}
		sendMsg(bot, chatID, "Выбран тренер: "+trainers[idx].Name+". Введите дату и время тренировки (например, 05.12 18:00):")
		return
	}

	switch data {
	case "m_list":
		if !isAdmin {
			return
		}
		list := dbListMemberships()
		if len(list) == 0 {
			sendMsg(bot, chatID, "Абонементов нет")
			return
		}
		for _, m := range list {
			sendMsg(bot, chatID, fmtMembership(m))
		}
	case "m_add":
		if !isAdmin {
			return
		}
		dialogs[chatID] = &dialog{Step: stepAddName}
		sendMsg(bot, chatID, "Введите имя владельца абонемента:")
	case "c_list":
		if !isAdmin {
			return
		}
		clients := dbListClients()
		if len(clients) == 0 {
			sendMsg(bot, chatID, "Клиентов нет")
			return
		}
		for _, c := range clients {
			sendMsg(bot, chatID, fmt.Sprintf("ID: %d | %s | тел. %s | %s", c.TelegramID, c.Name, c.Phone, c.Role))
		}
	case "b_list":
		if !isAdmin {
			return
		}
		bookings := dbListBookings()
		if len(bookings) == 0 {
			sendMsg(bot, chatID, "Записей нет")
			return
		}
		for _, b := range bookings {
			sendMsg(bot, chatID, fmt.Sprintf("ID: %d | %s → %s | %s", b.ID, b.Client, b.Trainer, b.Time))
		}
	case "tr_add":
		if !isAdmin {
			return
		}
		dialogs[chatID] = &dialog{Step: stepAddTrainer}
		sendMsg(bot, chatID, "Введите имя нового тренера:")
	case "buy_menu":
		if client == nil {
			sendMsg(bot, chatID, "Сначала зарегистрируйтесь: /start")
			return
		}
		delete(dialogs, chatID)
		var rows [][]tgbotapi.InlineKeyboardButton
		for n, t := range tariffs {
			rows = append(rows, tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData(
					fmt.Sprintf("%d мес. — %d руб.", t.Months, t.Price),
					fmt.Sprintf("buy_%d", n)),
			))
		}
		sendMenu(bot, chatID, "Выберите тариф:", rows...)
	case "my_m":
		if client == nil {
			sendMsg(bot, chatID, "Сначала зарегистрируйтесь: /start")
			return
		}
		list := dbListMembershipsByOwner(client.Name)
		if len(list) == 0 {
			sendMsg(bot, chatID, "У вас нет абонементов")
			return
		}
		for _, m := range list {
			sendMsg(bot, chatID, fmtMembership(m))
		}
	case "book_menu":
		if client == nil {
			sendMsg(bot, chatID, "Сначала зарегистрируйтесь: /start")
			return
		}
		delete(dialogs, chatID)
		trainers := dbListTrainers()
		if len(trainers) == 0 {
			sendMsg(bot, chatID, "Сейчас тренеров нет, зайдите позже")
			return
		}
		var rows [][]tgbotapi.InlineKeyboardButton
		for i, t := range trainers {
			rows = append(rows, tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData(t.Name, fmt.Sprintf("book_%d", i))))
		}
		sendMenu(bot, chatID, "Выберите тренера:", rows...)
	case "my_b":
		if client == nil {
			sendMsg(bot, chatID, "Сначала зарегистрируйтесь: /start")
			return
		}
		bookings := dbListBookingsByClient(client.Name)
		if len(bookings) == 0 {
			sendMsg(bot, chatID, "Записей нет")
			return
		}
		for _, b := range bookings {
			sendMsg(bot, chatID, fmt.Sprintf("ID: %d | %s → %s | %s", b.ID, b.Client, b.Trainer, b.Time))
		}
	}
}

func handleMessage(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	chatID := update.Message.Chat.ID
	text := strings.TrimSpace(update.Message.Text)

	// Команда /start: регистрация или меню по роли
	if text == "/start" {
		delete(dialogs, chatID)
		client := dbGetClient(chatID)
		if client == nil {
			dialogs[chatID] = &dialog{Step: stepRegName}
			sendMsg(bot, chatID, "Как вас зовут?")
			return
		}
		if chatID == adminID {
			adminMenu(bot, chatID)
		} else {
			clientMenu(bot, chatID)
		}
		return
	}


	if chatID == adminID {
		if strings.HasPrefix(text, "/delete ") {
			n, err := strconv.Atoi(strings.TrimSpace(text[8:]))
			if err != nil {
				sendMsg(bot, chatID, "Формат: /delete 3")
				return
			}
			if dbDeleteMembership(n) {
				sendMsg(bot, chatID, "🗑 Абонемент удалён")
			} else {
				sendMsg(bot, chatID, "Абонемент не найден")
			}
			return
		}
		if strings.HasPrefix(text, "/update ") {
			n, err := strconv.Atoi(strings.TrimSpace(text[8:]))
			if err != nil {
				sendMsg(bot, chatID, "Формат: /update 3")
				return
			}
			if _, ok := dbGetMembership(n); ok {
				dialogs[chatID] = &dialog{Step: stepUpdPrice, UpdID: n}
				sendMsg(bot, chatID, "Введите новую цену (число):")
			} else {
				sendMsg(bot, chatID, "Абонемент не найден")
			}
			return
		}
	}


	d := dialogs[chatID]
	if d == nil {
		sendMsg(bot, chatID, "Не понял. Напишите /start, чтобы начать.")
		return
	}

	switch d.Step {
	case stepRegName:
		d.Name = text
		d.Step = stepRegPhone
		sendMsg(bot, chatID, "Введите ваш телефон:")
	case stepRegPhone:
		role := "client"
		if chatID == adminID {
			role = "admin"
		}
		dbAddClient(Client{
			TelegramID: chatID,
			Name:       d.Name,
			Phone:      text,
			Role:       role,
		})
		delete(dialogs, chatID)
		sendMsg(bot, chatID, "✅ Регистрация завершена! Вы — "+role+".")
		if chatID == adminID {
			adminMenu(bot, chatID)
		} else {
			clientMenu(bot, chatID)
		}
	case stepAddName:
		d.Name = text
		d.Step = stepAddMonths
		sendMsg(bot, chatID, "Сколько месяцев (число)?")
	case stepAddMonths:
		n, err := strconv.Atoi(text)
		if err != nil || n <= 0 {
			sendMsg(bot, chatID, "Введите положительное число месяцев:")
			return
		}
		d.Months = n
		d.Step = stepAddPrice
		sendMsg(bot, chatID, "Введите цену (число, руб.):")
	case stepAddPrice:
		n, err := strconv.Atoi(text)
		if err != nil || n <= 0 {
			sendMsg(bot, chatID, "Введите положительное число:")
			return
		}
		m := dbAddMembership(d.Name, d.Months, n)
		delete(dialogs, chatID)
		sendMsg(bot, chatID, "✅ Абонемент добавлен!\n"+fmtMembership(m))
		adminMenu(bot, chatID)
	case stepAddTrainer:
		t := dbAddTrainer(text)
		delete(dialogs, chatID)
		sendMsg(bot, chatID, fmt.Sprintf("✅ Тренер добавлен: %s (ID %d)", t.Name, t.ID))
		adminMenu(bot, chatID)
	case stepUpdPrice:
		n, err := strconv.Atoi(text)
		if err != nil || n <= 0 {
			sendMsg(bot, chatID, "Введите положительное число:")
			return
		}
		if dbUpdateMembershipPrice(d.UpdID, n) {
			m, _ := dbGetMembership(d.UpdID)
			delete(dialogs, chatID)
			sendMsg(bot, chatID, "✅ Цена обновлена!\n"+fmtMembership(m))
		} else {
			delete(dialogs, chatID)
			sendMsg(bot, chatID, "Абонемент не найден")
		}
	case stepBookTime:
		client := dbGetClient(chatID)
		if client == nil {
			delete(dialogs, chatID)
			sendMsg(bot, chatID, "Сначала зарегистрируйтесь: /start")
			return
		}
		b := dbAddBooking(client.Name, d.Trainer, text)
		delete(dialogs, chatID)
		sendMsg(bot, chatID, "✅ Вы записаны!\n"+fmt.Sprintf("ID: %d | %s → %s | %s", b.ID, b.Client, b.Trainer, b.Time))
		clientMenu(bot, chatID)
	}
}
