package main

import (
	"fmt"
)

// Горутина-генератор чисел
func numberGenerator(ch chan<- int) {
	for i := 1; i <= 10; i++ {
		ch <- i // Отправляем числа в канал
	}
	close(ch) // Закрываем канал после отправки всех чисел
	fmt.Println("Генератор: все числа отправлены, канал закрыт")
}

// Горутина-потребитель чисел
func numberPrinter(ch <-chan int, done chan<- bool) {
	for num := range ch { // Читаем из канала, пока он не закрыт
		fmt.Printf("Потребитель: получил число %d\n", num)
	}
	done <- true // Сигнализируем о завершении
}

func main() {
	// Создаем канал для чисел
	numbers := make(chan int)
	// Создаем канал для сигнала о завершении
	done := make(chan bool)

	// Запускаем горутины
	go numberGenerator(numbers)
	go numberPrinter(numbers, done)

	// Ожидаем завершения потребителя
	<-done
	fmt.Println("Программа завершена")
}
