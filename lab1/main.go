package main

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"os"
	"time"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

// SortResult хранит результаты одного запуска сортировки
type SortResult struct {
	Time   float64
	Passes int
	Swaps  int
}

// SeriesStats хранит агрегированную статистику по серии
type SeriesStats struct {
	Size      int
	MinTime   float64
	MaxTime   float64
	AvgTime   float64
	AvgSwaps  float64
	AvgPasses float64
}

// bubbleSort выполняет сортировку пузырьком и возвращает количество проходов и обменов
func bubbleSort(arr []float64) (int, int) {
	n := len(arr)
	passes := 0
	swaps := 0
	for i := 0; i < n; i++ {
		swapped := false
		passes++
		for j := 0; j < n-i-1; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
				swaps++
				swapped = true
			}
		}
		if !swapped {
			break
		}
	}
	return passes, swaps
}

// generateArray создаёт массив случайных float64 в диапазоне [-1, 1]
func generateArray(size int) []float64 {
	arr := make([]float64, size)
	for i := range arr {
		arr[i] = rand.Float64()*2 - 1
	}
	return arr
}

// runBenchmark запускает тестирование и возвращает статистики по каждой серии
func runBenchmark(sizes []int, runsPerSeries int) []SeriesStats {
	var allStats []SeriesStats

	for _, size := range sizes {
		fmt.Printf("--- Размер массива: %d ---\n", size)

		var results []SortResult

		for run := 0; run < runsPerSeries; run++ {
			arr := generateArray(size)

			start := time.Now()
			passes, swaps := bubbleSort(arr)
			elapsed := time.Since(start).Seconds()

			results = append(results, SortResult{
				Time:   elapsed,
				Passes: passes,
				Swaps:  swaps,
			})

			fmt.Printf("  Run %2d: time=%.6f s, passes=%d, swaps=%d\n",
				run+1, elapsed, passes, swaps)
		}

		// Вычисляем статистики
		minT := results[0].Time
		maxT := results[0].Time
		sumT := 0.0
		sumSwaps := 0.0
		sumPasses := 0.0

		for _, r := range results {
			sumT += r.Time
			sumSwaps += float64(r.Swaps)
			sumPasses += float64(r.Passes)
			if r.Time < minT {
				minT = r.Time
			}
			if r.Time > maxT {
				maxT = r.Time
			}
		}

		n := float64(len(results))
		stats := SeriesStats{
			Size:      size,
			MinTime:   minT,
			MaxTime:   maxT,
			AvgTime:   sumT / n,
			AvgSwaps:  sumSwaps / n,
			AvgPasses: sumPasses / n,
		}
		allStats = append(allStats, stats)

		fmt.Printf("  Min: %.6f  Max: %.6f  Avg: %.6f\n", minT, maxT, stats.AvgTime)
		fmt.Printf("  Avg Swaps: %.0f  Avg Passes: %.0f\n\n", stats.AvgSwaps, stats.AvgPasses)
	}

	return allStats
}

// findConstantC подбирает константу c для O(c·N²) так, чтобы кривая была
// выше наихудшего времени, но не слишком далеко от него
func findConstantC(stats []SeriesStats) float64 {
	c := 0.0
	for _, s := range stats {
		candidate := s.MaxTime / math.Pow(float64(s.Size), 2)
		if candidate > c {
			c = candidate
		}
	}
	return c * 1.1
}

// ===================== Построение графиков =====================

// makeXYPoints создаёт набор точек из слайсов X и Y
func makeXYPoints(xs []float64, ys []float64) plotter.XYs {
	pts := make(plotter.XYs, len(xs))
	for i := range xs {
		pts[i].X = xs[i]
		pts[i].Y = ys[i]
	}
	return pts
}

// sizesToFloat конвертирует размеры в float64
func sizesToFloat(stats []SeriesStats) []float64 {
	xs := make([]float64, len(stats))
	for i, s := range stats {
		xs[i] = float64(s.Size)
	}
	return xs
}

// plotWorstVsON2 — совмещённый график наихудшего времени и O(N²)
func plotWorstVsON2(stats []SeriesStats, c float64) {
	p := plot.New()
	p.Title.Text = "Наихудшее время vs O(N²)"
	p.X.Label.Text = "Размер массива N"
	p.Y.Label.Text = "Время (секунды)"

	xs := sizesToFloat(stats)

	// Наихудшее время
	worstY := make([]float64, len(stats))
	for i, s := range stats {
		worstY[i] = s.MaxTime
	}
	worstLine, _ := plotter.NewLine(makeXYPoints(xs, worstY))
	worstLine.Color = color.RGBA{R: 220, G: 50, B: 50, A: 255}
	worstLine.Width = vg.Points(2)

	// O(N²)
	onY := make([]float64, len(stats))
	for i, s := range stats {
		onY[i] = c * math.Pow(float64(s.Size), 2)
	}
	onLine, _ := plotter.NewLine(makeXYPoints(xs, onY))
	onLine.Color = color.RGBA{R: 50, G: 50, B: 220, A: 255}
	onLine.Width = vg.Points(2)
	onLine.Dashes = []vg.Length{vg.Points(5), vg.Points(3)}

	p.Add(worstLine, onLine)
	p.Legend.Add("Наихудшее время", worstLine)
	p.Legend.Add(fmt.Sprintf("O(N²), c=%.2e", c), onLine)
	p.Legend.Top = true

	if err := p.Save(10*vg.Inch, 6*vg.Inch, "worst_vs_on2.png"); err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка сохранения графика: %v\n", err)
	}
	fmt.Println("Сохранён: worst_vs_on2.png")
}

// plotBestAvgWorst — совмещённый график лучшего, среднего и худшего времени
func plotBestAvgWorst(stats []SeriesStats) {
	p := plot.New()
	p.Title.Text = "Лучшее, среднее и худшее время"
	p.X.Label.Text = "Размер массива N"
	p.Y.Label.Text = "Время (секунды)"

	xs := sizesToFloat(stats)

	bestY := make([]float64, len(stats))
	avgY := make([]float64, len(stats))
	worstY := make([]float64, len(stats))
	for i, s := range stats {
		bestY[i] = s.MinTime
		avgY[i] = s.AvgTime
		worstY[i] = s.MaxTime
	}

	bestLine, _ := plotter.NewLine(makeXYPoints(xs, bestY))
	bestLine.Color = color.RGBA{R: 50, G: 150, B: 50, A: 255}
	bestLine.Width = vg.Points(2)

	avgLine, _ := plotter.NewLine(makeXYPoints(xs, avgY))
	avgLine.Color = color.RGBA{R: 50, G: 50, B: 220, A: 255}
	avgLine.Width = vg.Points(2)

	worstLine, _ := plotter.NewLine(makeXYPoints(xs, worstY))
	worstLine.Color = color.RGBA{R: 220, G: 50, B: 50, A: 255}
	worstLine.Width = vg.Points(2)

	p.Add(bestLine, avgLine, worstLine)
	p.Legend.Add("Наилучшее", bestLine)
	p.Legend.Add("Среднее", avgLine)
	p.Legend.Add("Наихудшее", worstLine)
	p.Legend.Top = true

	if err := p.Save(10*vg.Inch, 6*vg.Inch, "best_avg_worst.png"); err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка сохранения графика: %v\n", err)
	}
	fmt.Println("Сохранён: best_avg_worst.png")
}

// plotAvgSwaps — график среднего количества обменов
func plotAvgSwaps(stats []SeriesStats) {
	p := plot.New()
	p.Title.Text = "Среднее количество обменов"
	p.X.Label.Text = "Размер массива N"
	p.Y.Label.Text = "Количество обменов"

	xs := sizesToFloat(stats)
	ys := make([]float64, len(stats))
	for i, s := range stats {
		ys[i] = s.AvgSwaps
	}

	line, _ := plotter.NewLine(makeXYPoints(xs, ys))
	line.Color = color.RGBA{R: 150, G: 50, B: 200, A: 255}
	line.Width = vg.Points(2)

	p.Add(line)
	p.Legend.Add("Avg Swaps", line)
	p.Legend.Top = true

	if err := p.Save(10*vg.Inch, 6*vg.Inch, "avg_swaps.png"); err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка сохранения графика: %v\n", err)
	}
	fmt.Println("Сохранён: avg_swaps.png")
}

// plotPasses — график повторных обходов массива
func plotPasses(stats []SeriesStats) {
	p := plot.New()
	p.Title.Text = "Среднее количество проходов по массиву"
	p.X.Label.Text = "Размер массива N"
	p.Y.Label.Text = "Количество проходов"

	xs := sizesToFloat(stats)
	ys := make([]float64, len(stats))
	for i, s := range stats {
		ys[i] = s.AvgPasses
	}

	line, _ := plotter.NewLine(makeXYPoints(xs, ys))
	line.Color = color.RGBA{R: 50, G: 180, B: 180, A: 255}
	line.Width = vg.Points(2)

	p.Add(line)
	p.Legend.Add("Avg Passes", line)
	p.Legend.Top = true

	if err := p.Save(10*vg.Inch, 6*vg.Inch, "passes.png"); err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка сохранения графика: %v\n", err)
	}
	fmt.Println("Сохранён: passes.png")
}

func main() {
	rand.Seed(time.Now().UnixNano())

	sizes := []int{1000, 2000, 4000, 8000, 16000, 32000, 64000, 128000}
	runsPerSeries := 20

	fmt.Println("=== Тестирование сортировки пузырьком ===")
	fmt.Println()

	// Запуск сортировски
	stats := runBenchmark(sizes, runsPerSeries)

	// Вывод итоговой таблицы
	fmt.Println("\n=== Итоговая таблица ===")
	fmt.Printf("%-10s %-12s %-12s %-12s %-15s %-12s\n",
		"M", "Min(s)", "Max(s)", "Avg(s)", "Avg Swaps", "Avg Passes")
	for _, s := range stats {
		fmt.Printf("%-10d %-12.6f %-12.6f %-12.6f %-15.0f %-12.0f\n",
			s.Size, s.MinTime, s.MaxTime, s.AvgTime, s.AvgSwaps, s.AvgPasses)
	}

	// Подбор константы
	c := findConstantC(stats)
	fmt.Printf("\nПодобранная константа c = %.2e\n", c)

	// Построение графиков
	fmt.Println("\n=== Построение графиков ===")
	plotWorstVsON2(stats, c)
	plotBestAvgWorst(stats)
	plotAvgSwaps(stats)
	plotPasses(stats)

	fmt.Println("\nГотово! Все графики сохранены в текущую директорию.")
}