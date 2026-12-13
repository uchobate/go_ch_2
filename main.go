
package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	// проверяем размер среза
	if size <= 0 {
		return []int{}
	}
	// создаем срез длининой в константу и заполняем его случайными положительными числами в конце возвращаем заполненный срез
	data := make([]int, size)
	for i := 0; i < size; i++ {
		data[i] = rand.Intn(1000_000_000) + 1
	}
	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// проверяем длину среза если он равен 0 возвращаем 0
	if len(data) == 0 {
    return 0
	}
	// перебираем все элементы выбираем максимальный возвращаем
	max := data[0]
	for _, v := range data {
		if v > max {
			max = v
		}
	}
	// возвращаем найденый максимум
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	//проверяем длину среза если он равен 0 возвращаем 0
	if len(data) == 0 {
		return 0
	}
	//проверяем длину среза относительно чанков
	if len(data) < CHUNKS {
		return maximum(data)
	}
	//считаем размер одного чанка
	chunkSize := len(data) / CHUNKS
 	// создаем срез максимумов по чанкам
	results := make([]int, CHUNKS)
	// создание переменной WaitGroup для ожидания всех горутин
	var wg1 sync.WaitGroup
	// создаем цикл для запуска рутин с расчетом начального и конечного индекса и уменьшением счетчика при завершении работы горутины
	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize
		// приндительно сдвигаем конечную границе последнего чанка до длины среза
		if i == CHUNKS-1 {
			end = len(data)
		}
		wg1.Add(1)
		//запускаем горутину считающую максимум чанка зписываем результат
		go func(idx, s, e int) {
			defer wg1.Done()
			results[idx] = maximum(data[s:e])
		//передаём текущие значения, чтобы не захватить занятые переменные
		}(i, start, end)
	}
	// ждём завершения всех горутин
	wg1.Wait()
	// находим максимум среди максимумов чанков из нового среза
	return maximum(results)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	//генерируем срез
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	//записываем время старта
	start := time.Now()
	//запускаем поиск максимума в однопоточном режиме
	max := maximum(data)
	//считаем потраченное время в микросекундах
	lasting := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d mcs\n", max, lasting)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	//записываем время старта
	start = time.Now()
	//запускаем поиск максимума в многопоточном режиме
	max = maxChunks(data)
	//считаем потраченное время в микросекундах
	lasting = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d mcs\n", max, lasting)
}
