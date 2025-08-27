package main

import (
	"fmt"
	"log"
)

func main() {

	n := 0
	//Создание канала
	ch := make(chan int)

	//Запись количества горутин-воркеров в переменную n
	fmt.Println("Введите N (количество горутин-воркеров)")
	if _, err := fmt.Scan(&n); err != nil {
		log.Fatal(err)
	}

	//цикл с запуском воркеров
	for i := 0; i < n; i++ {
		go func() {
			for val := range ch {
				fmt.Printf("Воркер %v, прочитал %v\n", i, val)
			}
		}()
	}

	//Бесконечная запись данных в канал
	for i := 0; i > -1; i++ {
		ch <- i
	}
}
