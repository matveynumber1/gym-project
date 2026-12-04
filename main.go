package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Membership — абонемент (наша первая сущность)
type Membership struct {
	ID     int
	Name   string
	Months int
	Price  int
	Active bool
}

const dataFile = "data.json"

var memberships []Membership
var nextID = 1

// loadMemberships читает абонементы из файла, если он есть
func loadMemberships() {
	data, err := os.ReadFile(dataFile)
	if err != nil {
		return // файла ещё нет — начинаем с пустого списка
	}
	_ = json.Unmarshal(data, &memberships)
	// восстанавливаем счётчик ID, чтобы новые не совпадали со старыми
	for _, m := range memberships {
		if m.ID >= nextID {
			nextID = m.ID + 1
		}
	}
}

// saveMemberships записывает весь список в файл
func saveMemberships() {
	data, err := json.MarshalIndent(memberships, "", "  ")
	if err != nil {
		fmt.Println("Ошибка сохранения:", err)
		return
	}
	if err := os.WriteFile(dataFile, data, 0644); err != nil {
		fmt.Println("Ошибка записи файла:", err)
	}
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	loadMemberships()
	fmt.Println("Добро пожаловать в систему тренажёрного зала!")

	for {
		fmt.Println()
		fmt.Println("1. Показать все абонементы")
		fmt.Println("2. Добавить абонемент")
		fmt.Println("3. Поиск по названию")
		fmt.Println("4. Выход")
		fmt.Print("Выберите действие: ")

		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)

		switch text {
		case "1":
			listMemberships()
		case "2":
			addMembership(reader)
		case "3":
			searchMemberships(reader)
		case "4":
			fmt.Println("Пока!")
			return
		default:
			fmt.Println("Такого пункта нет, введите 1, 2, 3 или 4")
		}
	}
}

func listMemberships() {
	if len(memberships) == 0 {
		fmt.Println("Абонементов пока нет")
		return
	}
	for _, m := range memberships {
		status := "Активен"
		if !m.Active {
			status = "Истёк"
		}
		fmt.Printf("ID: %d | %s | срок: %d мес. | цена: %d руб. | статус: %s\n",
			m.ID, m.Name, m.Months, m.Price, status)
	}
}

func addMembership(reader *bufio.Reader) {
	fmt.Print("Название абонемента: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	fmt.Print("Срок в месяцах: ")
	monthsLine, _ := reader.ReadString('\n')
	months, err := strconv.Atoi(strings.TrimSpace(monthsLine))
	if err != nil {
		fmt.Println("Это не число, отмена")
		return
	}

	fmt.Print("Цена в рублях: ")
	priceLine, _ := reader.ReadString('\n')
	price, err := strconv.Atoi(strings.TrimSpace(priceLine))
	if err != nil {
		fmt.Println("Это не число, отмена")
		return
	}

	m := Membership{ID: nextID, Name: name, Months: months, Price: price, Active: true}
	nextID++
	memberships = append(memberships, m)
	saveMemberships()
	fmt.Println("Абонемент успешно добавлен и сохранён!")
}

func searchMemberships(reader *bufio.Reader) {
	fmt.Print("Введите часть названия для поиска: ")
	query, _ := reader.ReadString('\n')
	query = strings.TrimSpace(strings.ToLower(query))

	found := false
	for _, m := range memberships {
		if strings.Contains(strings.ToLower(m.Name), query) {
			status := "Активен"
			if !m.Active {
				status = "Истёк"
			}
			fmt.Printf("ID: %d | %s | срок: %d мес. | цена: %d руб. | статус: %s\n",
				m.ID, m.Name, m.Months, m.Price, status)
			found = true
		}
	}

	if !found {
		fmt.Println("Ничего не найдено")
	}
}
