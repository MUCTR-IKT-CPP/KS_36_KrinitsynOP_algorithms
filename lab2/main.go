package main

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"
	"time"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/plotutil"
	"gonum.org/v1/plot/vg"
)

// ===== Метрики =====
type Metrics struct {
	RecursionCalls int
	MaxDepth       int
	Swaps          int
	Duration       time.Duration
}

// ===== Быстрая сортировка (опорный — средний элемент) =====
func quickSort(arr []float64, m *Metrics, depth int) {
	m.RecursionCalls++
	if depth > m.MaxDepth {
		m.MaxDepth = depth
	}
	if len(arr) < 2 {
		return
	}
	low, high := 0, len(arr)-1
	pivot := arr[len(arr)/2]
	i, j := low, high
	for i <= j {
		for arr[i] < pivot {
			i++
		}
		for arr[j] > pivot {
			j--
		}
		if i <= j {
			arr[i], arr[j] = arr[j], arr[i]
			m.Swaps++
			i++
			j--
		}
	}
	if low < j {
		quickSort(arr[low:j+1], m, depth+1)
	}
	if i < high {
		quickSort(arr[i:high+1], m, depth+1)
	}
}

// ===== Генераторы массивов =====
func generateRandom(n int) []float64 {
	arr := make([]float64, n)
	for i := range arr {
		arr[i] = rand.Float64()*2 - 1
	}
	return arr
}

func generateSorted(n int) []float64 {
	arr := generateRandom(n)
	sort.Float64s(arr)
	return arr
}

func generateAllEqual(n int) []float64 {
	arr := make([]float64, n)
	val := rand.Float64()*2 - 1
	for i := range arr {
		arr[i] = val
	}
	return arr
}

// Массив для наихудшего случая при выборе среднего элемента как опорного.
// Строим антагонистический массив: симулируем quicksort в обратном порядке.
// Начинаем с отсортированного результата [0,1,2,...,n-1] и на каждом шаге
// «разбираем» partition обратно — ставим будущий опорный (средний по индексу)
// так, чтобы он оказался максимальным/минимальным и давал разбиение (n-1, 0).
func generateWorstMiddlePivot(n int) []float64 {
	// Массив, который мы будем модифицировать
	arr := make([]float64, n)
	for i := range arr {
		arr[i] = float64(i) // отсортированный [0..n-1]
	}
	// Рекурсивно строим worst case
	buildWorstForMiddle(arr, 0, n-1)
	// Нормализуем в [-1, 1]
	for i := range arr {
		arr[i] = arr[i]/float64(n)*2 - 1
	}
	return arr
}

// buildWorstForMiddle перестраивает arr[lo..hi] так, чтобы:
// arr[mid] был максимальным на каждом уровне рекурсии quicksort,
// что даёт разбиение (n-1, 0) и деградацию до O(N²).
// Итеративная версия — без рекурсии, чтобы не переполнить стек при генерации.
func buildWorstForMiddle(arr []float64, lo, hi int) {
	// Сначала проходим от всего массива к подмассивам размером 1,
	// на каждом шаге запоминая mid и убирая максимум в конец
	type frame struct {
		lo, hi, mid int
		maxVal      float64
	}
	var stack []frame

	for lo < hi {
		n := hi - lo + 1
		mid := lo + n/2

		// Находим максимум
		maxIdx := lo
		for i := lo + 1; i <= hi; i++ {
			if arr[i] > arr[maxIdx] {
				maxIdx = i
			}
		}
		arr[mid], arr[maxIdx] = arr[maxIdx], arr[mid]

		// Запоминаем mid и maxVal, перемещаем макс в конец
		stack = append(stack, frame{lo, hi, mid, arr[mid]})
		arr[mid], arr[hi] = arr[hi], arr[mid]

		// Переходим к lo..hi-1
		hi = hi - 1
	}

	// Обратный проход: возвращаем максимумы в позиции mid
	for i := len(stack) - 1; i >= 0; i-- {
		f := stack[i]
		// Сдвигаем элементы mid..hi-1 вправо, ставим макс в mid
		for j := f.hi; j > f.mid; j-- {
			arr[j] = arr[j-1]
		}
		arr[f.mid] = f.maxVal
	}
}

// Массив для наихудшего случая при детерминированном выборе (первый элемент).
// Уже отсортированный массив даёт O(N²) при pivot=first.
func generateWorstDeterministic(n int) []float64 {
	arr := make([]float64, n)
	for i := range arr {
		arr[i] = float64(i)/float64(n)*2 - 1
	}
	return arr
}

// ===== Запуск серий =====
type SeriesResult struct {
	Size    int
	Metrics []Metrics
}

func runSeries(genFunc func(int) []float64, sizes []int, runs int) []SeriesResult {
	results := make([]SeriesResult, len(sizes))
	for si, size := range sizes {
		results[si] = SeriesResult{Size: size, Metrics: make([]Metrics, runs)}
		for r := 0; r < runs; r++ {
			arr := genFunc(size)
			m := Metrics{}
			start := time.Now()
			quickSort(arr, &m, 0)
			m.Duration = time.Since(start)
			results[si].Metrics[r] = m
		}
	}
	return results
}

// ===== Статистика =====
type Stats struct {
	Min, Max, Avg float64
}

func calcStats(values []float64) Stats {
	if len(values) == 0 {
		return Stats{}
	}
	mn, mx, sum := values[0], values[0], 0.0
	for _, v := range values {
		if v < mn {
			mn = v
		}
		if v > mx {
			mx = v
		}
		sum += v
	}
	return Stats{Min: mn, Max: mx, Avg: sum / float64(len(values))}
}

func getTimeStats(metrics []Metrics) Stats {
	vals := make([]float64, len(metrics))
	for i, m := range metrics {
		vals[i] = float64(m.Duration.Microseconds())
	}
	return calcStats(vals)
}

func getDepthStats(metrics []Metrics) Stats {
	vals := make([]float64, len(metrics))
	for i, m := range metrics {
		vals[i] = float64(m.MaxDepth)
	}
	return calcStats(vals)
}

func getSwapsStats(metrics []Metrics) Stats {
	vals := make([]float64, len(metrics))
	for i, m := range metrics {
		vals[i] = float64(m.Swaps)
	}
	return calcStats(vals)
}

func getCallsStats(metrics []Metrics) Stats {
	vals := make([]float64, len(metrics))
	for i, m := range metrics {
		vals[i] = float64(m.RecursionCalls)
	}
	return calcStats(vals)
}

// ===== Таблица в консоль =====
func printTable(title string, results []SeriesResult, getStats func([]Metrics) Stats, unit string) {
	fmt.Println()
	fmt.Println(strings.Repeat("=", 80))
	fmt.Printf("  %s (%s)\n", title, unit)
	fmt.Println(strings.Repeat("=", 80))
	fmt.Printf("%-10s %15s %15s %15s\n", "Размер", "Мин", "Средн", "Макс")
	fmt.Println(strings.Repeat("-", 80))
	for _, r := range results {
		s := getStats(r.Metrics)
		fmt.Printf("%-10d %15.2f %15.2f %15.2f\n", r.Size, s.Min, s.Avg, s.Max)
	}
	fmt.Println(strings.Repeat("-", 80))
}

// ===== O(N log N) с подбором константы =====
func findConstant(sizes []int, worstTimes []float64) float64 {
	maxRatio := 0.0
	for i, n := range sizes {
		nf := float64(n)
		nlogn := nf * math.Log2(nf)
		ratio := worstTimes[i] / nlogn
		if ratio > maxRatio {
			maxRatio = ratio
		}
	}
	return maxRatio * 1.3
}

// ===== Построение графиков через gonum/plot =====

func makePts(sizes []int, values []float64) plotter.XYs {
	pts := make(plotter.XYs, len(sizes))
	for i := range sizes {
		pts[i].X = float64(sizes[i])
		pts[i].Y = values[i]
	}
	return pts
}

var (
	colorBlue   = color.RGBA{R: 31, G: 119, B: 180, A: 255}
	colorOrange = color.RGBA{R: 255, G: 127, B: 14, A: 255}
	colorGreen  = color.RGBA{R: 44, G: 160, B: 44, A: 255}
	colorRed    = color.RGBA{R: 214, G: 39, B: 40, A: 255}
	colorPurple = color.RGBA{R: 148, G: 103, B: 189, A: 255}
)

func saveLineChart(filename, title, xLabel, yLabel string, sizes []int,
	datasets [][]float64, labels []string, colors []color.RGBA) error {

	p := plot.New()
	p.Title.Text = title
	p.Title.Padding = vg.Points(10)
	p.X.Label.Text = xLabel
	p.Y.Label.Text = yLabel
	p.Legend.Top = true
	p.Legend.Left = false
	p.Add(plotter.NewGrid())

	for i, ds := range datasets {
		pts := makePts(sizes, ds)

		line, points, err := plotter.NewLinePoints(pts)
		if err != nil {
			return err
		}

		c := colors[i%len(colors)]
		line.Color = c
		line.Width = vg.Points(2.5)

		points.Shape = plotutil.DefaultGlyphShapes[i%len(plotutil.DefaultGlyphShapes)]
		points.Color = c
		points.Radius = vg.Points(4)

		p.Add(line, points)
		p.Legend.Add(labels[i], line, points)
	}

	return p.Save(10*vg.Inch, 6*vg.Inch, filename)
}

func main() {
	// Увеличиваем максимальный размер стека для глубокой рекурсии worst case
	debug.SetMaxStack(1 << 30) // 1 GB

	rand.Seed(time.Now().UnixNano())

	sizes := []int{1000, 2000, 4000, 8000, 16000, 32000, 64000, 128000}
	// Для worst_mid: O(N²) при больших N работает долго, но тестируем все размеры
	sizesWorst := []int{1000, 2000, 4000, 8000, 16000, 32000, 64000, 128000}
	runs := 20
	runsWorst := 3 // меньше запусков для O(N²) теста (128000 будет идти несколько минут)

	chartsDir := "charts"
	os.MkdirAll(chartsDir, 0755)

	type TestCase struct {
		Name    string
		Short   string
		GenFunc func(int) []float64
		Sizes   []int
		Runs    int
	}

	testCases := []TestCase{
		{"Случайный массив", "random", generateRandom, sizes, runs},
		{"Отсортированный массив", "sorted", generateSorted, sizes, runs},
		{"Массив с одинаковыми элементами", "equal", generateAllEqual, sizes, runs},
		{"Худший случай (опорный — средний)", "worst_mid", generateWorstMiddlePivot, sizesWorst, runsWorst},
		{"Худший случай (детерминированный)", "worst_det", generateWorstDeterministic, sizes, runs},
	}

	allResults := make(map[string][]SeriesResult)

	for _, tc := range testCases {
		fmt.Printf("\n╔══════════════════════════════════════════════════════════════╗\n")
		fmt.Printf("║  Тестирование: %-45s║\n", tc.Name)
		fmt.Printf("╚══════════════════════════════════════════════════════════════╝\n")

		results := runSeries(tc.GenFunc, tc.Sizes, tc.Runs)
		allResults[tc.Name] = results

		// Сводные таблицы в консоль
		printTable("Время выполнения", results, getTimeStats, "мкс")
		printTable("Глубина рекурсии", results, getDepthStats, "уровней")
		printTable("Количество обменов", results, getSwapsStats, "обменов")
		printTable("Вызовы рекурсии", results, getCallsStats, "вызовов")

		// Собираем данные для графиков
		curSizes := tc.Sizes
		minTimes := make([]float64, len(curSizes))
		avgTimes := make([]float64, len(curSizes))
		maxTimes := make([]float64, len(curSizes))
		minDepth := make([]float64, len(curSizes))
		avgDepth := make([]float64, len(curSizes))
		maxDepth := make([]float64, len(curSizes))
		minSwaps := make([]float64, len(curSizes))
		avgSwaps := make([]float64, len(curSizes))
		maxSwaps := make([]float64, len(curSizes))
		minCalls := make([]float64, len(curSizes))
		avgCalls := make([]float64, len(curSizes))
		maxCalls := make([]float64, len(curSizes))

		for i, r := range results {
			ts := getTimeStats(r.Metrics)
			minTimes[i], avgTimes[i], maxTimes[i] = ts.Min, ts.Avg, ts.Max
			ds := getDepthStats(r.Metrics)
			minDepth[i], avgDepth[i], maxDepth[i] = ds.Min, ds.Avg, ds.Max
			ss := getSwapsStats(r.Metrics)
			minSwaps[i], avgSwaps[i], maxSwaps[i] = ss.Min, ss.Avg, ss.Max
			cs := getCallsStats(r.Metrics)
			minCalls[i], avgCalls[i], maxCalls[i] = cs.Min, cs.Avg, cs.Max
		}

		// Подбор константы
		c := findConstant(curSizes, maxTimes)
		oNLogN := make([]float64, len(curSizes))
		for i, n := range curSizes {
			nf := float64(n)
			oNLogN[i] = c * nf * math.Log2(nf)
		}

		fmt.Printf("\n  Подобранная константа c = %.6f\n", c)
		fmt.Printf("  O(c·N·log₂N) для каждого размера:\n")
		for i, n := range curSizes {
			fmt.Printf("    N=%6d:  O(N·logN) = %12.2f мкс,  Worst = %12.2f мкс\n",
				n, oNLogN[i], maxTimes[i])
		}

		// ===== ГРАФИКИ PNG =====
		prefix := filepath.Join(chartsDir, tc.Short)

		// 1) Наихудшее время vs O(N·log₂N)
		if err := saveLineChart(
			prefix+"_1_worst_vs_nlogn.png",
			tc.Name+"\nНаихудшее время vs O(N·log₂N)",
			"Размер массива (N)", "Время (мкс)",
			curSizes,
			[][]float64{maxTimes, oNLogN},
			[]string{"Наихудшее время", "O(c·N·log₂N)"},
			[]color.RGBA{colorRed, colorPurple},
		); err != nil {
			fmt.Printf("  ОШИБКА: %v\n", err)
		} else {
			fmt.Printf("  >> %s\n", prefix+"_1_worst_vs_nlogn.png")
		}

		// 2) Время: мин / средн / макс
		if err := saveLineChart(
			prefix+"_2_time.png",
			tc.Name+"\nВремя выполнения: мин / средн / макс",
			"Размер массива (N)", "Время (мкс)",
			curSizes,
			[][]float64{minTimes, avgTimes, maxTimes},
			[]string{"Минимум", "Среднее", "Максимум"},
			[]color.RGBA{colorGreen, colorBlue, colorRed},
		); err != nil {
			fmt.Printf("  ОШИБКА: %v\n", err)
		} else {
			fmt.Printf("  >> %s\n", prefix+"_2_time.png")
		}

		// 3) Глубина рекурсии
		if err := saveLineChart(
			prefix+"_3_depth.png",
			tc.Name+"\nГлубина рекурсии: мин / средн / макс",
			"Размер массива (N)", "Глубина (уровней)",
			curSizes,
			[][]float64{minDepth, avgDepth, maxDepth},
			[]string{"Минимум", "Среднее", "Максимум"},
			[]color.RGBA{colorGreen, colorBlue, colorRed},
		); err != nil {
			fmt.Printf("  ОШИБКА: %v\n", err)
		} else {
			fmt.Printf("  >> %s\n", prefix+"_3_depth.png")
		}

		// 4) Обмены
		if err := saveLineChart(
			prefix+"_4_swaps.png",
			tc.Name+"\nКоличество обменов: мин / средн / макс",
			"Размер массива (N)", "Количество обменов",
			curSizes,
			[][]float64{minSwaps, avgSwaps, maxSwaps},
			[]string{"Минимум", "Среднее", "Максимум"},
			[]color.RGBA{colorGreen, colorBlue, colorRed},
		); err != nil {
			fmt.Printf("  ОШИБКА: %v\n", err)
		} else {
			fmt.Printf("  >> %s\n", prefix+"_4_swaps.png")
		}

		// 5) Вызовы рекурсии
		if err := saveLineChart(
			prefix+"_5_calls.png",
			tc.Name+"\nВызовы рекурсивной функции: мин / средн / макс",
			"Размер массива (N)", "Количество вызовов",
			curSizes,
			[][]float64{minCalls, avgCalls, maxCalls},
			[]string{"Минимум", "Среднее", "Максимум"},
			[]color.RGBA{colorGreen, colorBlue, colorRed},
		); err != nil {
			fmt.Printf("  ОШИБКА: %v\n", err)
		} else {
			fmt.Printf("  >> %s\n", prefix+"_5_calls.png")
		}
	}

	// ===== Итоговая сводная таблица =====
	fmt.Println()
	fmt.Println(strings.Repeat("█", 95))
	fmt.Println("  ИТОГОВАЯ СВОДНАЯ ТАБЛИЦА ВСЕХ ТЕСТОВ")
	fmt.Println(strings.Repeat("█", 95))

	header := fmt.Sprintf("%-10s", "Размер")
	for _, tc := range testCases {
		short := tc.Name
		if len(short) > 14 {
			short = short[:14]
		}
		header += fmt.Sprintf(" %14s", short)
	}

	printSummary := func(label string, getStats func([]Metrics) Stats, format string) {
		fmt.Printf("\n  %s:\n", label)
		fmt.Printf("  %s\n", header)
		fmt.Printf("  %s\n", strings.Repeat("-", 10+15*len(testCases)))
		for _, size := range sizes {
			line := fmt.Sprintf("%-10d", size)
			for _, tc := range testCases {
				res := allResults[tc.Name]
				found := false
				for _, r := range res {
					if r.Size == size {
						s := getStats(r.Metrics)
						line += fmt.Sprintf(" %14s", fmt.Sprintf(format, s.Avg))
						found = true
						break
					}
				}
				if !found {
					line += fmt.Sprintf(" %14s", "—")
				}
			}
			fmt.Printf("  %s\n", line)
		}
	}

	printSummary("Среднее время выполнения (мкс)", getTimeStats, "%.1f")
	printSummary("Средняя глубина рекурсии", getDepthStats, "%.1f")
	printSummary("Среднее количество обменов", getSwapsStats, "%.0f")
	printSummary("Среднее количество вызовов рекурсии", getCallsStats, "%.0f")

	fmt.Println()
	fmt.Printf("\n  Все графики (25 шт.) сохранены в папку: %s/\n\n", chartsDir)
}