package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Car struct {
	ID           int
	Manufacturer string
	Model        string
	Year         int
	IsUsed       bool
	Price        float64
}

type CarManager struct {
	cars   []Car
	nextID int
}

func NewCarManager() *CarManager {
	return &CarManager{
		cars:   make([]Car, 0),
		nextID: 1,
	}
}

func (cm *CarManager) Create(manufacturer, model string, year int, isUsed bool, price float64) {
	car := Car{
		ID:           cm.nextID,
		Manufacturer: manufacturer,
		Model:        model,
		Year:         year,
		IsUsed:       isUsed,
		Price:        price,
	}
	cm.cars = append(cm.cars, car)
	cm.nextID++
	fmt.Printf("Автомобиль успешно добавлен! ID: %d\n", car.ID)
}

func (cm *CarManager) Read() {
	if len(cm.cars) == 0 {
		fmt.Println("Каталог пуст.")
		return
	}
	fmt.Println("\n--- Каталог автомобилей ---")
	for _, car := range cm.cars {
		status := "Новая"
		if car.IsUsed {
			status = "Б/у"
		}
		fmt.Printf("ID: %d | Производитель: %s | Модель: %s | Год: %d | Состояние: %s | Цена: %.2f\n",
			car.ID, car.Manufacturer, car.Model, car.Year, status, car.Price)
	}
	fmt.Println()
}

func (cm *CarManager) ReadByID(id int) *Car {
	for i := range cm.cars {
		if cm.cars[i].ID == id {
			return &cm.cars[i]
		}
	}
	return nil
}

func (cm *CarManager) Update(id int, manufacturer, model string, year int, isUsed bool, price float64) bool {
	for i := range cm.cars {
		if cm.cars[i].ID == id {
			cm.cars[i].Manufacturer = manufacturer
			cm.cars[i].Model = model
			cm.cars[i].Year = year
			cm.cars[i].IsUsed = isUsed
			cm.cars[i].Price = price
			fmt.Println("Автомобиль успешно обновлён!")
			return true
		}
	}
	fmt.Println("Автомобиль с таким ID не найден.")
	return false
}

func (cm *CarManager) Delete(id int) bool {
	for i := range cm.cars {
		if cm.cars[i].ID == id {
			cm.cars = append(cm.cars[:i], cm.cars[i+1:]...)
			fmt.Println("Автомобиль успешно удалён!")
			return true
		}
	}
	fmt.Println("Автомобиль с таким ID не найден.")
	return false
}

func readString(scanner *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func readInt(scanner *bufio.Scanner, prompt string) int {
	for {
		input := readString(scanner, prompt)
		if num, err := strconv.Atoi(input); err == nil {
			return num
		}
		fmt.Println("Некорректное число. Попробуйте снова.")
	}
}

func readFloat(scanner *bufio.Scanner, prompt string) float64 {
	for {
		input := readString(scanner, prompt)
		if num, err := strconv.ParseFloat(input, 64); err == nil {
			return num
		}
		fmt.Println("Некорректное число. Попробуйте снова.")
	}
}

func readBool(scanner *bufio.Scanner, prompt string) bool {
	for {
		input := readString(scanner, prompt)
		input = strings.ToLower(input)
		switch input {
		case "y", "yes", "да", "1":
			return true
		case "n", "no", "нет", "0":
			return false
		}
		fmt.Println("Введите 'да'/'нет', 'y'/'n' или '1'/'0'.")
	}
}

func main() {
	manager := NewCarManager()
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Добро пожаловать в систему управления каталогом автомобилей!")

	for {
		fmt.Println("\nВыберите действие:")
		fmt.Println("1. Добавить автомобиль (Create)")
		fmt.Println("2. Показать все автомобили (Read)")
		fmt.Println("3. Обновить автомобиль (Update)")
		fmt.Println("4. Удалить автомобиль (Delete)")
		fmt.Println("5. Выход")

		choice := readString(scanner, "Ваш выбор: ")

		switch choice {
		case "1":
			manufacturer := readString(scanner, "Производитель: ")
			model := readString(scanner, "Модель: ")
			year := readInt(scanner, "Год выпуска: ")
			isUsed := readBool(scanner, "Б/у? (да/нет): ")
			price := readFloat(scanner, "Цена: ")
			manager.Create(manufacturer, model, year, isUsed, price)

		case "2":
			manager.Read()

		case "3":
			id := readInt(scanner, "Введите ID автомобиля для обновления: ")
			if manager.ReadByID(id) == nil {
				fmt.Println("Автомобиль с таким ID не найден.")
				continue
			}
			manufacturer := readString(scanner, "Новый производитель: ")
			model := readString(scanner, "Новая модель: ")
			year := readInt(scanner, "Новый год выпуска: ")
			isUsed := readBool(scanner, "Новое состояние (Б/у?): ")
			price := readFloat(scanner, "Новая цена: ")
			manager.Update(id, manufacturer, model, year, isUsed, price)

		case "4":
			id := readInt(scanner, "Введите ID автомобиля для удаления: ")
			manager.Delete(id)

		case "5":
			fmt.Println("До свидания!")
			os.Exit(0)

		default:
			fmt.Println("Неверный выбор. Попробуйте снова.")
		}
	}
}
