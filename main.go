package main

import (
	"fmt"
	"os"
	"strconv"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	token := os.Getenv("TELEGRAM_TOKEN")
	if token == "" {
		fmt.Println("Не задана переменная окружения TELEGRAM_TOKEN")
		return
	}

	adminID, _ = strconv.ParseInt(os.Getenv("ADMIN_ID"), 10, 64)

	initDB()

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		fmt.Println("Ошибка подключения:", err)
		return
	}
	fmt.Printf("Authorized on %s\n", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		handleTelegramUpdate(bot, update)
	}
}
