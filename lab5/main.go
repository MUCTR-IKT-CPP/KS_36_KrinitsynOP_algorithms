package main

import (
	"fmt"
	"math/rand"
	"sort"
	"time"
)

// ===================== СТРУКТУРЫ ДАННЫХ =====================

// Edge — ребро взвешенного графа: откуда, куда, вес
type Edge struct {
	From   int
	To     int
	Weight int
}

// Graph — взвешенный неориентированный граф.
// Хранит количество вершин, список рёбер и матрицу смежности.
type Graph struct {
	VertexCount int
	Edges       []Edge
	AdjMatrix   [][]int // 0 — нет ребра, иначе — вес
}

// ===================== СИСТЕМА НЕПЕРЕСЕКАЮЩИХСЯ МНОЖЕСТВ (DSU) =====================

// DSU (Disjoint Set Union) — структура для эффективного объединения множеств
// и проверки принадлежности элементов одному множеству.
// Используется в алгоритме Краскала для определения, соединяет ли ребро
// две разные компоненты связности (не образует ли цикл).
type DSU struct {
	parent []int // parent[i] — родитель вершины i
	rank   []int // rank[i] — ранг дерева с корнем i (для балансировки)
}

// NewDSU создаёт DSU на n элементов. Изначально каждый элемент — отдельное множество.
func NewDSU(n int) *DSU {
	parent := make([]int, n)
	rank := make([]int, n)
	for i := 0; i < n; i++ {
		parent[i] = i // каждый элемент — корень своего множества
	}
	return &DSU{parent: parent, rank: rank}
}

// Find находит корень множества, к которому принадлежит элемент x.
// Применяется сжатие путей: все промежуточные вершины перенаправляются к корню.
func (d *DSU) Find(x int) int {
	if d.parent[x] != x {
		d.parent[x] = d.Find(d.parent[x]) // рекурсивное сжатие пути
	}
	return d.parent[x]
}

// Union объединяет множества, содержащие элементы x и y.
// Возвращает true, если множества были разными (объединение произошло),
// и false, если x и y уже в одном множестве.
// Используется объединение по рангу для балансировки дерева.
func (d *DSU) Union(x, y int) bool {
	rootX := d.Find(x)
	rootY := d.Find(y)
	if rootX == rootY {
		return false // уже в одном множестве — ребро создаёт цикл
	}
	// Подвешиваем дерево с меньшим рангом к дереву с большим
	if d.rank[rootX] < d.rank[rootY] {
		d.parent[rootX] = rootY
	} else if d.rank[rootX] > d.rank[rootY] {
		d.parent[rootY] = rootX
	} else {
		d.parent[rootY] = rootX
		d.rank[rootX]++
	}
	return true
}

// ===================== ГЕНЕРАТОР ГРАФА =====================

// GenerateWeightedGraph создаёт взвешенный связный неориентированный граф.
// vertexCount — количество вершин, minDegree — минимальная степень каждой вершины.
// Веса рёбер — случайные от 1 до 20.
// Связность гарантируется: сначала строится остовное дерево (случайная перестановка),
// затем добавляются рёбра до выполнения условия минимальной степени.
func GenerateWeightedGraph(vertexCount, minDegree int) *Graph {
	// Инициализация матрицы смежности нулями
	adjMatrix := make([][]int, vertexCount)
	for i := range adjMatrix {
		adjMatrix[i] = make([]int, vertexCount)
	}

	// Массив для подсчёта степени каждой вершины
	degree := make([]int, vertexCount)
	var edges []Edge

	// Вспомогательная функция: добавить ребро (u, v) с весом w
	addEdge := func(u, v, w int) {
		adjMatrix[u][v] = w
		adjMatrix[v][u] = w
		edges = append(edges, Edge{From: u, To: v, Weight: w})
		degree[u]++
		degree[v]++
	}

	// Шаг 1: Построение остовного дерева для гарантии связности.
	// Случайная перестановка вершин, последовательное соединение.
	perm := rand.Perm(vertexCount)
	for i := 1; i < vertexCount; i++ {
		u := perm[i-1]
		v := perm[i]
		w := rand.Intn(20) + 1
		addEdge(u, v, w)
	}

	// Шаг 2: Добавляем рёбра, пока каждая вершина не достигнет минимальной степени.
	for {
		allOk := true
		for v := 0; v < vertexCount; v++ {
			for degree[v] < minDegree {
				allOk = false
				u := rand.Intn(vertexCount)
				if u == v || adjMatrix[v][u] != 0 {
					continue
				}
				w := rand.Intn(20) + 1
				addEdge(v, u, w)
			}
		}
		if allOk {
			break
		}
	}

	return &Graph{
		VertexCount: vertexCount,
		Edges:       edges,
		AdjMatrix:   adjMatrix,
	}
}

// ===================== ВЫВОД МАТРИЦЫ СМЕЖНОСТИ =====================

// PrintAdjacencyMatrix выводит матрицу смежности графа.
// Для экономии места выводятся только графы до 20 вершин.
func (g *Graph) PrintAdjacencyMatrix() {
	if g.VertexCount > 20 {
		fmt.Printf("  [Матрица %dx%d — вывод пропущен для экономии места]\n", g.VertexCount, g.VertexCount)
		return
	}
	// Заголовок столбцов
	fmt.Printf("%4s", "")
	for j := 0; j < g.VertexCount; j++ {
		fmt.Printf("%4d", j+1)
	}
	fmt.Println()
	// Строки матрицы
	for i := 0; i < g.VertexCount; i++ {
		fmt.Printf("%4d", i+1)
		for j := 0; j < g.VertexCount; j++ {
			fmt.Printf("%4d", g.AdjMatrix[i][j])
		}
		fmt.Println()
	}
}

// ===================== АЛГОРИТМ КРАСКАЛА =====================

// Kruskal строит минимальное остовное дерево (MST) взвешенного связного
// неориентированного графа. Возвращает список рёбер MST и его суммарный вес.
//
// Алгоритм:
// 1. Сортируем все рёбра по весу по возрастанию.
// 2. Создаём DSU (систему непересекающихся множеств) на V вершинах.
// 3. Перебираем рёбра в порядке возрастания веса:
//    — если ребро соединяет вершины из разных компонент, добавляем его в MST;
//    — если из одной компоненты — пропускаем (иначе будет цикл).
// 4. Останавливаемся, когда в MST набрано V-1 ребро.
//
// Сложность: O(E log E) из-за сортировки рёбер.
func Kruskal(g *Graph) ([]Edge, int) {
	// Копируем рёбра и сортируем по весу
	sortedEdges := make([]Edge, len(g.Edges))
	copy(sortedEdges, g.Edges)
	sort.Slice(sortedEdges, func(i, j int) bool {
		return sortedEdges[i].Weight < sortedEdges[j].Weight
	})

	dsu := NewDSU(g.VertexCount)
	var mstEdges []Edge
	totalWeight := 0

	// Перебираем рёбра в порядке возрастания веса
	for _, edge := range sortedEdges {
		// Пытаемся объединить компоненты вершин From и To
		if dsu.Union(edge.From, edge.To) {
			// Ребро соединяет разные компоненты — добавляем в MST
			mstEdges = append(mstEdges, edge)
			totalWeight += edge.Weight
			// MST содержит ровно V-1 рёбер
			if len(mstEdges) == g.VertexCount-1 {
				break
			}
		}
	}

	return mstEdges, totalWeight
}

// ===================== ВЫВОД РЕЗУЛЬТАТОВ MST =====================

// PrintMST печатает список рёбер минимального остовного дерева и его суммарный вес.
func PrintMST(mstEdges []Edge, totalWeight int) {
	if len(mstEdges) > 30 {
		fmt.Printf("  MST содержит %d рёбер, суммарный вес: %d\n", len(mstEdges), totalWeight)
		fmt.Println("  [Вывод рёбер пропущен для экономии места]")
		return
	}
	fmt.Println("  Рёбра MST:")
	for i, e := range mstEdges {
		fmt.Printf("    %2d) %d — %d, вес = %d\n", i+1, e.From+1, e.To+1, e.Weight)
	}
	fmt.Printf("  Суммарный вес MST: %d\n", totalWeight)
}

// ===================== MAIN: ТЕСТИРОВАНИЕ И БЕНЧМАРК =====================

func main() {
	rand.Seed(time.Now().UnixNano())

	// Конфигурация тестов: (количество вершин, минимальная степень)
	// согласно заданию: [10, 20, 50, 100] вершин с мин. степенью [3, 4, 10, 20]
	tests := []struct {
		vertices  int
		minDegree int
	}{
		{10, 3},
		{20, 4},
		{50, 10},
		{100, 20},
	}

	fmt.Println("=== Лабораторная работа: Алгоритм Краскала ===")
	fmt.Println("Вариант 4: Минимальное остовное дерево (MST)")
	fmt.Println()

	// Массивы для хранения результатов бенчмарка
	var benchVertices []int
	var benchTimes []float64

	for _, t := range tests {
		fmt.Printf("--- Граф: %d вершин, мин. степень %d ---\n", t.vertices, t.minDegree)

		// Генерация графа
		g := GenerateWeightedGraph(t.vertices, t.minDegree)
		fmt.Printf("  Рёбер: %d\n", len(g.Edges))

		// Вывод матрицы смежности
		fmt.Println("  Матрица смежности:")
		g.PrintAdjacencyMatrix()
		fmt.Println()

		// Серия тестов: замеряем время работы Краскала
		numTests := 5
		if t.vertices <= 20 {
			numTests = 10 // для маленьких графов больше тестов
		}

		var totalDuration time.Duration
		var mstEdges []Edge
		var mstWeight int

		for i := 0; i < numTests; i++ {
			start := time.Now()
			mstEdges, mstWeight = Kruskal(g)
			elapsed := time.Since(start)
			totalDuration += elapsed
		}

		avgTime := totalDuration / time.Duration(numTests)
		fmt.Printf("  Среднее время (Краскал, %d тестов): %v\n", numTests, avgTime)

		// Вывод MST
		PrintMST(mstEdges, mstWeight)
		fmt.Println()

		// Сохраняем результаты для графика
		benchVertices = append(benchVertices, t.vertices)
		benchTimes = append(benchTimes, float64(avgTime.Microseconds()))
	}

	// Итоговая таблица бенчмарков
	fmt.Println("=== Результаты бенчмарка ===")
	fmt.Printf("%-12s %-20s\n", "Вершин (N)", "Время (мкс)")
	for i := range benchVertices {
		fmt.Printf("%-12d %-20.0f\n", benchVertices[i], benchTimes[i])
	}
	fmt.Println()
	fmt.Println("Данные для построения графика (X = кол-во вершин, Y = время в мкс):")
	for i := range benchVertices {
		fmt.Printf("  N=%d → %.0f мкс\n", benchVertices[i], benchTimes[i])
	}
}