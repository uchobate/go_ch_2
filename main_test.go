package main

import "testing"

// Тест генератора 
func TestGenerateRandomElements(t *testing.T) {
	// Проверяем крайние и обычные размеры.
	for _, size := range []int{0, 1, 20, 1000} {
		data := generateRandomElements(size)
		// проверяем длину созданного среза
		if len(data) != size {
			t.Fatalf("size=%d: ожидалась длина %d, получено %d", size, size, len(data))
		}
		// проверяем, что все  числа положительные
		for _, v := range data {
			if v <= 0 {
				t.Fatalf("size=%d: найдено неположительное число %d", size, v)
			}
		}
	}
}

// TestMaximum поиск максимума с крайними случаями 
func TestMaximum(t *testing.T) {
	cases := []struct {
		name string
		data []int
		want int
	}{
		{"пустой", []int{}, 0},
		{"один элемент", []int{42}, 42},
		{"возрастающий", []int{1, 2, 3, 4}, 4},
		{"убывающий", []int{10, 9, 7, 5, 3}, 10},
		{"максимум в середине", []int{1, 95, 7}, 95},
		{"все значения одинаковые", []int{3, 3, 3}, 3},
		{"с отрицательными значениями", []int{-56, -2, -7}, -2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := maximum(c.data); got != c.want {
				t.Errorf("maximum(%v) = %d, ожидалось %d", c.data, got, c.want)
			}
		})
	}
}
