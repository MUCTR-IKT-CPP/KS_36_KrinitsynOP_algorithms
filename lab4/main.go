
package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// ======================== СТРУКТУРА ГРАФА ========================

// Edge описывает ребро графа: откуда (From), куда (To)
type Edge struct {
	From int
	To   int
}

// Graph — класс графа. Хранит количество вершин, список рёбер
// и флаг направленности. Не занимается генерацией.
type Graph struct {
	vertexCount int    // количество вершин
	edges       []Edge // список рёбер
	directed    bool   // true = ориентированный граф
}

// NewGraph создаёт новый граф с заданным числом вершин и направленностью
func NewGraph(vertexCount int, directed bool) *Graph {
	return &Graph{
		vertexCount: vertexCount,
		edges:       make([]Edge, 0),
		directed:    directed,
	}
}

// AddEdge добавляет ребро в граф
func (g *Graph) AddEdge(from, to int) {
	g.edges = append(g.edges, Edge{From: from, To: to})
}

// VertexCount возвращает количество вершин
func (g *Graph) VertexCount() int {
	return g.vertexCount
}

// EdgeList возвращает список рёбер графа
func (g *Graph) EdgeList() []Edge {
	return g.edges
}

// AdjacencyList возвращает список смежности в виде map[вершина][]смежные_вершины
func (g *Graph) AdjacencyList() map[int][]int {
	adj := make(map[int][]int)
	// Инициализируем пустые списки для всех вершин
	for i := 0; i < g.vertexCount; i++ {
		adj[i] = []int{}
	}
	// Заполняем список смежности по рёбрам
	for _, e := range g.edges {
		adj[e.From] = append(adj[e.From], e.To)
		// Для неориентированного графа добавляем обратное ребро
		if !g.directed {
			adj[e.To] = append(adj[e.To], e.From)
		}
	}
	return adj
}

// AdjacencyMatrix возвращает матрицу смежности размером V×V
func (g *Graph) AdjacencyMatrix() [][]int {
	n := g.vertexCount
	matrix := make([][]int, n)
	for i := range matrix {
		matrix[i] = make([]int, n)
	}
	// Проставляем 1 для каждого ребра
	for _, e := range g.edges {
		matrix[e.From][e.To] = 1
		if !g.directed {
			matrix[e.To][e.From] = 1
		}
	}
	return matrix
}

// IncidenceMatrix возвращает матрицу инцидентности размером V×E
// Для ориентированного графа: -1 = исток, 1 = сток
// Для неориентированного: 1 = вершина инцидентна ребру
func (g *Graph) IncidenceMatrix() [][]int {
	n := g.vertexCount
	m := len(g.edges)
	matrix := make([][]int, n)
	for i := range matrix {
		matrix[i] = make([]int, m)
	}
	for j, e := range g.edges {
		if g.directed {
			matrix[e.From][j] = -1 // исток
			matrix[e.To][j] = 1    // сток
		} else {
			matrix[e.From][j] = 1
			matrix[e.To][j] = 1
		}
	}
	return matrix
}

// ======================== ГЕНЕРАТОР ГРАФОВ ========================

// GraphGeneratorConfig — параметры генератора случайных графов
type GraphGeneratorConfig struct {
	MinVertices    int  // минимальное количество вершин
	MaxVertices    int  // максимальное количество вершин
	MinEdges       int  // минимальное количество рёбер
	MaxEdges       int  // максимальное количество рёбер
	MaxEdgesPerV   int  // максимальное количество рёбер на одну вершину
	Directed       bool // генерировать ориентированный граф
	MaxInDegree    int  // макс. входящих рёбер (для ориентированного)
	MaxOutDegree   int  // макс. исходящих рёбер (для ориентированного)
}

// GenerateGraph генерирует случайный граф по заданным параметрам
func GenerateGraph(cfg GraphGeneratorConfig) *Graph {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Определяем случайное число вершин в заданном диапазоне
	vertexCount := cfg.MinVertices + rng.Intn(cfg.MaxVertices-cfg.MinVertices+1)

	// Определяем максимально возможное число рёбер для графа
	maxPossible := vertexCount * (vertexCount - 1)
	if !cfg.Directed {
		maxPossible /= 2
	}

	// Ограничиваем число рёбер сверху
	maxEdges := cfg.MaxEdges
	if maxEdges > maxPossible {
		maxEdges = maxPossible
	}
	minEdges := cfg.MinEdges
	if minEdges > maxEdges {
		minEdges = maxEdges
	}

	// Случайное число рёбер в диапазоне [minEdges, maxEdges]
	edgeCount := minEdges
	if maxEdges > minEdges {
		edgeCount = minEdges + rng.Intn(maxEdges-minEdges+1)
	}

	graph := NewGraph(vertexCount, cfg.Directed)

	// Множество уже добавленных рёбер (для исключения дубликатов)
	existingEdges := make(map[[2]int]bool)

	// Счётчики степеней вершин
	degree := make([]int, vertexCount)    // общая степень (для неориентированного)
	inDeg := make([]int, vertexCount)     // входящая степень
	outDeg := make([]int, vertexCount)    // исходящая степень

	attempts := 0
	maxAttempts := edgeCount * 100 // ограничение на число попыток

	for len(graph.edges) < edgeCount && attempts < maxAttempts {
		attempts++

		// Генерируем случайную пару вершин
		from := rng.Intn(vertexCount)
		to := rng.Intn(vertexCount)

		// Запрещаем петли
		if from == to {
			continue
		}

		// Для неориентированного графа нормализуем порядок
		key := [2]int{from, to}
		if !cfg.Directed && from > to {
			key = [2]int{to, from}
		}

		// Проверяем, нет ли уже такого ребра
		if existingEdges[key] {
			continue
		}

		// Проверяем ограничение на степень вершины
		if !cfg.Directed {
			if degree[from] >= cfg.MaxEdgesPerV || degree[to] >= cfg.MaxEdgesPerV {
				continue
			}
		} else {
			// Для ориентированного проверяем in/out степени
			if outDeg[from] >= cfg.MaxOutDegree || inDeg[to] >= cfg.MaxInDegree {
				continue
			}
			if degree[from] >= cfg.MaxEdgesPerV || degree[to] >= cfg.MaxEdgesPerV {
				continue
			}
		}

		// Добавляем ребро
		graph.AddEdge(from, to)
		existingEdges[key] = true

		if cfg.Directed {
			outDeg[from]++
			inDeg[to]++
			degree[from]++
			degree[to]++
		} else {
			degree[from]++
			degree[to]++
		}
	}

	return graph
}

// ======================== АЛГОРИТМЫ ПОИСКА ПУТИ ========================

// BFS — поиск кратчайшего пути в ширину от start до end.
// Возвращает путь (слайс вершин) и флаг найденности.
func BFS(g *Graph, start, end int) ([]int, bool) {
	adj := g.AdjacencyList()
	visited := make([]bool, g.VertexCount())
	parent := make([]int, g.VertexCount())
	for i := range parent {
		parent[i] = -1
	}

	// Очередь для обхода в ширину
	queue := []int{start}
	visited[start] = true

	for len(queue) > 0 {
		// Извлекаем первый элемент из очереди
		curr := queue[0]
		queue = queue[1:]

		// Если дошли до цели — восстанавливаем путь
		if curr == end {
			return reconstructPath(parent, start, end), true
		}

		// Обходим всех соседей текущей вершины
		for _, neighbor := range adj[curr] {
			if !visited[neighbor] {
				visited[neighbor] = true
				parent[neighbor] = curr
				queue = append(queue, neighbor)
			}
		}
	}

	// Путь не найден
	return nil, false
}

// DFS — поиск пути в глубину от start до end.
// Возвращает путь (слайс вершин) и флаг найденности.
func DFS(g *Graph, start, end int) ([]int, bool) {
	adj := g.AdjacencyList()
	visited := make([]bool, g.VertexCount())
	parent := make([]int, g.VertexCount())
	for i := range parent {
		parent[i] = -1
	}

	// Стек для обхода в глубину
	stack := []int{start}

	for len(stack) > 0 {
		// Извлекаем верхний элемент стека
		curr := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if visited[curr] {
			continue
		}
		visited[curr] = true

		// Если дошли до цели — восстанавливаем путь
		if curr == end {
			return reconstructPath(parent, start, end), true
		}

		// Обходим всех соседей текущей вершины
		for _, neighbor := range adj[curr] {
			if !visited[neighbor] {
				parent[neighbor] = curr
				stack = append(stack, neighbor)
			}
		}
	}

	// Путь не найден
	return nil, false
}

// reconstructPath восстанавливает путь из массива предков
func reconstructPath(parent []int, start, end int) []int {
	path := []int{}
	for v := end; v != -1; v = parent[v] {
		path = append([]int{v}, path...)
		if v == start {
			break
		}
	}
	return path
}

// ======================== ЗАМЕР ВРЕМЕНИ И ТЕСТИРОВАНИЕ ========================

// BenchmarkResult хранит результаты замера для одного графа
type BenchmarkResult struct {
	Vertices   int
	Edges      int
	BFSTime    time.Duration
	DFSTime    time.Duration
	BFSFound   bool
	DFSFound   bool
	BFSPathLen int
	DFSPathLen int
}

func main() {
	fmt.Println("=== Лабораторная работа №3: Генератор графов, BFS и DFS ===")
	fmt.Println()

	// Параметры 10 графов с возрастающим числом вершин и рёбер
	testCases := []struct {
		vertices int
		edges    int
	}{
		{100, 300},
		{500, 2000},
		{1000, 5000},
		{2000, 12000},
		{5000, 30000},
		{10000, 80000},
		{20000, 150000},
		{50000, 400000},
		{100000, 800000},
		{200000, 1500000},
	}

	results := make([]BenchmarkResult, 0)
	rng := rand.New(rand.NewSource(42))

	for i, tc := range testCases {
		fmt.Printf("--- Тест %d: V=%d, E=%d ---\n", i+1, tc.vertices, tc.edges)

		// Настраиваем генератор
		cfg := GraphGeneratorConfig{
			MinVertices:  tc.vertices,
			MaxVertices:  tc.vertices,
			MinEdges:     tc.edges,
			MaxEdges:     tc.edges,
			MaxEdgesPerV: tc.vertices, // без ограничения на вершину
			Directed:     false,
			MaxInDegree:  tc.vertices,
			MaxOutDegree: tc.vertices,
		}

		// Генерация графа
		graph := GenerateGraph(cfg)
		fmt.Printf("  Сгенерировано: V=%d, E=%d\n", graph.VertexCount(), len(graph.EdgeList()))

		// Выбираем случайные точки A и B
		start := rng.Intn(graph.VertexCount())
		end := rng.Intn(graph.VertexCount())
		for end == start {
			end = rng.Intn(graph.VertexCount())
		}
		fmt.Printf("  Поиск пути: %d -> %d\n", start, end)

		// Замер BFS
		tStart := time.Now()
		bfsPath, bfsFound := BFS(graph, start, end)
		bfsTime := time.Since(tStart)

		// Замер DFS
		tStart = time.Now()
		dfsPath, dfsFound := DFS(graph, start, end)
		dfsTime := time.Since(tStart)

		bfsLen := 0
		if bfsFound {
			bfsLen = len(bfsPath)
		}
		dfsLen := 0
		if dfsFound {
			dfsLen = len(dfsPath)
		}

		fmt.Printf("  BFS: найден=%v, длина=%d, время=%v\n", bfsFound, bfsLen, bfsTime)
		fmt.Printf("  DFS: найден=%v, длина=%d, время=%v\n", dfsFound, dfsLen, dfsTime)
		fmt.Println()

		results = append(results, BenchmarkResult{
			Vertices:   graph.VertexCount(),
			Edges:      len(graph.EdgeList()),
			BFSTime:    bfsTime,
			DFSTime:    dfsTime,
			BFSFound:   bfsFound,
			DFSFound:   dfsFound,
			BFSPathLen: bfsLen,
			DFSPathLen: dfsLen,
		})
	}

	// Вывод сводной таблицы
	fmt.Println("=== СВОДНАЯ ТАБЛИЦА РЕЗУЛЬТАТОВ ===")
	fmt.Printf("%-6s %-10s %-12s %-15s %-15s %-8s %-8s\n",
		"№", "Вершины", "Рёбра", "BFS (мс)", "DFS (мс)", "BFS?", "DFS?")
	fmt.Println(strings.Repeat("-", 80))

	for i, r := range results {
		bfsMs := float64(r.BFSTime.Microseconds()) / 1000.0
		dfsMs := float64(r.DFSTime.Microseconds()) / 1000.0
		fmt.Printf("%-6d %-10d %-12d %-15.3f %-15.3f %-8v %-8v\n",
			i+1, r.Vertices, r.Edges, bfsMs, dfsMs, r.BFSFound, r.DFSFound)
	}

	// Вывод данных для построения графика
	fmt.Println()
	fmt.Println("=== ДАННЫЕ ДЛЯ ГРАФИКА (CSV) ===")
	fmt.Println("vertices,edges,bfs_us,dfs_us")
	for _, r := range results {
		fmt.Printf("%d,%d,%d,%d\n", r.Vertices, r.Edges,
			r.BFSTime.Microseconds(), r.DFSTime.Microseconds())
	}

	// Демонстрация всех представлений на маленьком графе
	fmt.Println()
	fmt.Println("=== ДЕМОНСТРАЦИЯ ПРЕДСТАВЛЕНИЙ ГРАФА (маленький граф) ===")
	demoCfg := GraphGeneratorConfig{
		MinVertices:  5,
		MaxVertices:  5,
		MinEdges:     6,
		MaxEdges:     6,
		MaxEdgesPerV: 4,
		Directed:     false,
		MaxInDegree:  4,
		MaxOutDegree: 4,
	}
	demo := GenerateGraph(demoCfg)

	fmt.Printf("Граф: %d вершин, %d рёбер, ориентированный=%v\n",
		demo.VertexCount(), len(demo.EdgeList()), demo.directed)

	// Список рёбер
	fmt.Println("\nСписок рёбер:")
	for _, e := range demo.EdgeList() {
		fmt.Printf("  %d -- %d\n", e.From, e.To)
	}

	// Список смежности
	fmt.Println("\nСписок смежности:")
	adj := demo.AdjacencyList()
	for i := 0; i < demo.VertexCount(); i++ {
		fmt.Printf("  %d: %v\n", i, adj[i])
	}

	// Матрица смежности
	fmt.Println("\nМатрица смежности:")
	am := demo.AdjacencyMatrix()
	for i := 0; i < demo.VertexCount(); i++ {
		fmt.Printf("  %v\n", am[i])
	}

	// Матрица инцидентности
	fmt.Println("\nМатрица инцидентности:")
	im := demo.IncidenceMatrix()
	for i := 0; i < demo.VertexCount(); i++ {
		fmt.Printf("  %v\n", im[i])
	}
}