package main

import (
	"fmt"
	"math/rand"
	"time"
)

// ===================== РЕШЕНИЕ ЗАДАЧИ О КАМНЯХ (TIMUS 1005) =====================

// minDifference разделяет камни на две кучи с минимальной разностью весов.
//
// Сведение к задаче о рюкзаке:
// 1. Считаем суммарный вес S всех камней.
// 2. Нужно набрать подмножество с максимальным весом M, не превышающим S/2.
//    Это классическая задача о рюкзаке (0/1 knapsack): каждый камень — предмет,
//    его вес = его ценность, вместимость рюкзака = S/2.
// 3. Ответ: S - 2*M. Интуиция: если одна куча весит M, вторая — S-M,
//    разница = (S-M) - M = S - 2*M.
//
// Используется одномерный dp-массив (оптимизация по памяти):
// dp[j] = true, если можно набрать ровно вес j из рассмотренных камней.
// Обход по j идёт справа налево, чтобы каждый камень использовался не более одного раза.
func minDifference(weights []int) int {
	// Суммарный вес
	totalSum := 0
	for _, w := range weights {
		totalSum += w
	}

	half := totalSum / 2

	// dp[j] = true, если можно набрать суммарный вес ровно j
	dp := make([]bool, half+1)
	dp[0] = true // пустое подмножество имеет вес 0

	// Для каждого камня обновляем dp справа налево
	for _, w := range weights {
		// Обратный порядок: от half до w, чтобы не использовать камень дважды
		for j := half; j >= w; j-- {
			if dp[j-w] {
				dp[j] = true
			}
		}
	}

	// Ищем максимальный достижимый вес <= half
	bestM := 0
	for j := half; j >= 0; j-- {
		if dp[j] {
			bestM = j
			break
		}
	}

	// Разница между кучами
	return totalSum - 2*bestM
}


// ===================== ГЕНЕРАТОР И ТЕСТЫ =====================

// generateStones создаёт случайный набор от 1 до 20 камней с весами от 1 до 10000
func generateStones() []int {
	n := rand.Intn(20) + 1 // от 1 до 20 камней
	stones := make([]int, n)
	for i := range stones {
		stones[i] = rand.Intn(10000) + 1 // от 1 до 10000
	}
	return stones
}

// bruteForceMinDiff — перебор всех подмножеств для проверки (только для n <= 20).
// Каждый камень идёт либо в кучу A, либо в кучу B.
// Перебираем все 2^n вариантов через битовую маску.
func bruteForceMinDiff(weights []int) int {
	n := len(weights)
	totalSum := 0
	for _, w := range weights {
		totalSum += w
	}

	bestDiff := totalSum // худший случай: все камни в одной куче
	// Перебор всех подмножеств (маска от 0 до 2^n - 1)
	total := 1 << n
	for mask := 0; mask < total; mask++ {
		sumA := 0
		for i := 0; i < n; i++ {
			if mask&(1<<i) != 0 {
				sumA += weights[i]
			}
		}
		diff := totalSum - 2*sumA
		if diff < 0 {
			diff = -diff
		}
		if diff < bestDiff {
			bestDiff = diff
		}
	}
	return bestDiff
}

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("=== Лабораторная работа №10: Разделение камней (задача о рюкзаке) ===")
	fmt.Println()

	// ==================== Проверка на примерах из условия ====================
	fmt.Println("=== Проверка на тестовых примерах ===")

	testCases := []struct {
		weights  []int
		expected int
	}{
		{[]int{5, 8, 13, 27, 14}, 3},
		{[]int{1, 2, 3, 4, 5}, 1},
		{[]int{10, 10}, 0},
		{[]int{7}, 7},
		{[]int{1, 1, 1, 1}, 0},
		{[]int{100, 200, 300}, 0},
	}

	for i, tc := range testCases {
		result := minDifference(tc.weights)
		status := "✓"
		if result != tc.expected {
			status = "✗"
		}
		fmt.Printf("  Тест %d: камни=%v → разница=%d (ожидалось %d) %s\n",
			i+1, tc.weights, result, tc.expected, status)
	}
	fmt.Println()

	// ==================== Верификация: DP vs перебор ====================
	fmt.Println("=== Верификация: DP vs полный перебор (100 случайных тестов) ===")

	errors := 0
	for i := 0; i < 100; i++ {
		// Генерируем маленький набор (до 18 камней) для проверки перебором
		n := rand.Intn(18) + 1
		stones := make([]int, n)
		for j := range stones {
			stones[j] = rand.Intn(1000) + 1
		}

		dpResult := minDifference(stones)
		bfResult := bruteForceMinDiff(stones)

		if dpResult != bfResult {
			fmt.Printf("  ОШИБКА: камни=%v, DP=%d, перебор=%d\n", stones, dpResult, bfResult)
			errors++
		}
	}
	if errors == 0 {
		fmt.Println("  Все 100 тестов пройдены, DP = перебор ✓")
	} else {
		fmt.Printf("  Ошибок: %d\n", errors)
	}
	fmt.Println()

	// ==================== Генерация и решение ====================
	fmt.Println("=== Генерация случайных наборов камней ===")

	for test := 1; test <= 10; test++ {
		stones := generateStones()

		totalSum := 0
		for _, w := range stones {
			totalSum += w
		}

		diff := minDifference(stones)

		pileA := (totalSum + diff) / 2 // вес бо́льшей кучи
		pileB := (totalSum - diff) / 2 // вес меньшей кучи

		fmt.Printf("  Тест %2d: %2d камней, сумма=%6d → куча1=%6d, куча2=%6d, разница=%d\n",
			test, len(stones), totalSum, pileA, pileB, diff)
	}
	fmt.Println()

	// ==================== Замер производительности ====================
	fmt.Println("=== Производительность DP-решения ===")
	fmt.Printf("%-10s %-15s %-15s %-15s\n", "Камней", "Макс. вес", "Сумма", "Время")

	for _, n := range []int{5, 10, 15, 20} {
		stones := make([]int, n)
		for i := range stones {
			stones[i] = rand.Intn(10000) + 1
		}

		totalSum := 0
		for _, w := range stones {
			totalSum += w
		}

		start := time.Now()
		// Запускаем 1000 раз для точного замера
		var result int
		for iter := 0; iter < 1000; iter++ {
			result = minDifference(stones)
		}
		elapsed := time.Since(start) / 1000

		fmt.Printf("%-10d %-15d %-15d %-15v (разница=%d)\n",
			n, 10000, totalSum, elapsed, result)
	}
}


