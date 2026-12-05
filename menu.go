package main

import (
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func sendMsg(bot *tgbotapi.BotAPI, chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	if _, err := bot.Send(msg); err != nil {
		fmt.Println("Ошибка отправки:", err)
	}
}

func sendMenu(bot *tgbotapi.BotAPI, chatID int64, text string, rows ...[]tgbotapi.InlineKeyboardButton) {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(rows...)
	if _, err := bot.Send(msg); err != nil {
		fmt.Println("Ошибка отправки меню:", err)
	}
}

func adminMenu(bot *tgbotapi.BotAPI, chatID int64) {
	sendMenu(bot, chatID, "Панель администратора:",
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("📋 Все абонементы", "m_list"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("➕ Добавить абонемент", "m_add"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("👥 Клиенты", "c_list"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("📅 Все записи", "b_list"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🏋 Добавить тренера", "tr_add"),
		),
	)
}

func clientMenu(bot *tgbotapi.BotAPI, chatID int64) {
	sendMenu(bot, chatID, "Главное меню:",
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("💳 Купить абонемент", "buy_menu"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🗂 Мои абонементы", "my_m"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🏋 Записаться на тренировку", "book_menu"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("📅 Мои записи", "my_b"),
		),
	)
}

func fmtMembership(m Membership) string {
	status := "Активен"
	if !m.Active {
		status = "Истёк"
	}
	return fmt.Sprintf("ID: %d | %s | %d мес. | %d руб. | %s", m.ID, m.Owner, m.Months, m.Price, status)
}
