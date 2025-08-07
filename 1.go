package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done() // Уменьшаем счетчик WaitGroup при завершении
	fmt.Printf("Горутина %d начала работу\n", id)
	// Имитация выполнения работы
	time.Sleep(time.Duration(id) * time.Second)
	fmt.Printf("Горутина %d завершила работу\n", id)
}
func main() {
	var wg sync.WaitGroup

	// Запускаем 3 горутины
	for i := 1; i <= 3; i++ {
		wg.Add(1) // Увеличиваем счетчик WaitGroup для каждой горутины
		go worker(i, &wg)
	}

	fmt.Println("Основной поток ожидает завершения горутин...")
	wg.Wait() // Ожидаем завершения всех горутин
	fmt.Println("Все горутины завершили работу. Программа завершается.")
}
