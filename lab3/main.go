package main

import (
	"fmt"
	"math/rand"
	"runtime"
	"strings"
	"time"
)

func main() {
	fmt.Println("===== Тест 1: 1000 целых чисел =====")
	testIntegers()

	fmt.Println("\n===== Тест 2: 10 строк =====")
	testStrings()

	fmt.Println("\n===== Тест 3: 100 Person, фильтрация по возрасту =====")
	testPersons()

	fmt.Println("\n===== Тест 4: Инверсия отсортированной последовательности =====")
	testInversion()

	fmt.Println("\n===== Тест 5: Сравнение двух реализаций (10 000 элементов) =====")
	testPerformance()
}

// ─── Тест 1: заполняем очередь 1000 числами от -1000 до 1000 ───
// Считаем сумму, среднее, минимум и максимум.
func testIntegers() {
	for _, name := range []string{"LinkedQueue", "TwoStackQueue"} {
		var q Queue[int]
		if name == "LinkedQueue" {
			q = NewLinkedQueue[int]()
		} else {
			q = NewTwoStackQueue[int]()
		}

		rng := rand.New(rand.NewSource(42))
		for i := 0; i < 1000; i++ {
			q.Enqueue(rng.Intn(2001) - 1000) // число от -1000 до 1000
		}

		sum, min, max := 0, 1<<31, -(1 << 31)
		count := 0
		// Обходим очередь через итератор — как обычный range
		for v := range q.Iterator() {
			sum += v
			if v < min {
				min = v
			}
			if v > max {
				max = v
			}
			count++
		}
		avg := float64(sum) / float64(count)
		fmt.Printf("[%s] Кол-во=%d Сумма=%d Среднее=%.2f Мин=%d Макс=%d\n",
			name, count, sum, avg, min, max)
	}
}

// ─── Тест 2: вставка и изъятие 10 строк ───
func testStrings() {
	words := []string{"альфа", "бета", "гамма", "дельта", "эпсилон",
		"дзета", "эта", "тета", "йота", "каппа"}

	for _, name := range []string{"LinkedQueue", "TwoStackQueue"} {
		var q Queue[string]
		if name == "LinkedQueue" {
			q = NewLinkedQueue[string]()
		} else {
			q = NewTwoStackQueue[string]()
		}

		// Добавляем все строки
		for _, w := range words {
			q.Enqueue(w)
		}
		fmt.Printf("[%s] После добавления: size=%d\n", name, q.Size())

		// Показываем содержимое через итератор
		var items []string
		for v := range q.Iterator() {
			items = append(items, v)
		}
		fmt.Printf("  Содержимое: %s\n", strings.Join(items, ", "))

		// Извлекаем 3 элемента
		for i := 0; i < 3; i++ {
			val, _ := q.Dequeue()
			fmt.Printf("  Dequeue -> %s\n", val)
		}
		fmt.Printf("  После 3 Dequeue: size=%d\n", q.Size())

		// Добавляем ещё 2
		q.Enqueue("лямбда")
		q.Enqueue("мю")
		fmt.Printf("  После 2 Enqueue: size=%d\n", q.Size())
	}
}

// ─── Тест 3: 100 Person, фильтр по возрасту ───
// Генерируем 100 людей со случайными ФИО и датой рождения (1980–2020).
// Находим младше 20 лет и старше 30 лет, кладём в новые очереди.
// Проверяем, что в новых очередях нет «не подходящих» элементов.
func testPersons() {
	lastNames := []string{"Иванов", "Петров", "Сидоров", "Козлов", "Новиков",
		"Морозов", "Волков", "Алексеев", "Лебедев", "Семёнов"}
	firstNames := []string{"Алексей", "Дмитрий", "Сергей", "Андрей", "Артём",
		"Максим", "Иван", "Кирилл", "Михаил", "Никита"}
	middleNames := []string{"Алексеевич", "Дмитриевич", "Сергеевич", "Андреевич",
		"Артёмович", "Максимович", "Иванович", "Кириллович", "Михайлович", "Никитич"}

	rng := rand.New(rand.NewSource(123))
	now := time.Date(2026, 3, 22, 0, 0, 0, 0, time.UTC)

	// Заполняем очередь 100 людьми
	q := NewLinkedQueue[Person]()
	for i := 0; i < 100; i++ {
		// Случайная дата рождения между 1980 и 2020
		days := rng.Intn(14610) // примерно 40 лет в днях
		bd := time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, days)
		p := Person{
			LastName:   lastNames[rng.Intn(len(lastNames))],
			FirstName:  firstNames[rng.Intn(len(firstNames))],
			MiddleName: middleNames[rng.Intn(len(middleNames))],
			BirthDate:  bd,
		}
		q.Enqueue(p)
	}
	fmt.Printf("Всего людей: %d\n", q.Size())

	// Фильтруем: младше 20 и старше 30
	under20 := NewLinkedQueue[Person]()
	over30 := NewLinkedQueue[Person]()
	for p := range q.Iterator() {
		age := p.Age(now)
		if age < 20 {
			under20.Enqueue(p)
		} else if age > 30 {
			over30.Enqueue(p)
		}
	}

	fmt.Printf("Младше 20: %d\n", under20.Size())
	fmt.Printf("Старше 30: %d\n", over30.Size())

	// Проверяем правильность — ищем «не подходящих»
	badUnder := 0
	for p := range under20.Iterator() {
		if p.Age(now) >= 20 {
			badUnder++
		}
	}
	badOver := 0
	for p := range over30.Iterator() {
		if p.Age(now) <= 30 {
			badOver++
		}
	}
	fmt.Printf("Неподходящих в 'младше 20': %d\n", badUnder)
	fmt.Printf("Неподходящих в 'старше 30': %d\n", badOver)
}

// ─── Тест 4: инверсия содержимого ───
// Заполняем очередь числами 1..10 по возрастанию.
// Инвертируем порядок, используя ТОЛЬКО Enqueue/Dequeue (без итератора).
func testInversion() {
	for _, name := range []string{"LinkedQueue", "TwoStackQueue"} {
		var q Queue[int]
		if name == "LinkedQueue" {
			q = NewLinkedQueue[int]()
		} else {
			q = NewTwoStackQueue[int]()
		}

		for i := 1; i <= 10; i++ {
			q.Enqueue(i)
		}
		fmt.Printf("[%s] До инверсии: ", name)
		printQueue(q)

		// Инверсия: используем вспомогательную очередь
		var temp Queue[int]
		if name == "LinkedQueue" {
			temp = NewLinkedQueue[int]()
		} else {
			temp = NewTwoStackQueue[int]()
		}
		// На каждом шаге «прокручиваем» очередь, оставляя последний элемент,
		// затем переносим его в temp.
		n := q.Size()
		for i := n; i > 0; i-- {
			// Прокручиваем i-1 элементов: достаём из начала, кладём в конец
			for j := 0; j < i-1; j++ {
				val, _ := q.Dequeue()
				q.Enqueue(val)
			}
			// Теперь в начале — последний из оставшихся, переносим в temp
			val, _ := q.Dequeue()
			temp.Enqueue(val)
		}
		// Переносим обратно из temp в q
		for !temp.IsEmpty() {
			val, _ := temp.Dequeue()
			q.Enqueue(val)
		}

		fmt.Printf("[%s] После инверсии: ", name)
		printQueue(q)
	}
}

// printQueue — печатает содержимое очереди через итератор.
func printQueue[T any](q Queue[T]) {
	first := true
	for v := range q.Iterator() {
		if !first {
			fmt.Print(", ")
		}
		fmt.Print(v)
		first = false
	}
	fmt.Println()
}

// ─── Тест 5: сравнение двух реализаций на 10 000 элементах ───
// Замеряем время вставки, изъятия и потребление памяти.
func testPerformance() {
	const N = 10000

	// --- LinkedQueue ---
	runtime.GC()
	var memBefore, memAfter runtime.MemStats
	runtime.ReadMemStats(&memBefore)

	lq := NewLinkedQueue[int]()
	startIns := time.Now()
	for i := 0; i < N; i++ {
		lq.Enqueue(i)
	}
	durInsLinked := time.Since(startIns)

	runtime.ReadMemStats(&memAfter)
	memLinked := memAfter.TotalAlloc - memBefore.TotalAlloc

	startDel := time.Now()
	for i := 0; i < N; i++ {
		lq.Dequeue()
	}
	durDelLinked := time.Since(startDel)

	// --- TwoStackQueue ---
	runtime.GC()
	runtime.ReadMemStats(&memBefore)

	tsq := NewTwoStackQueue[int]()
	startIns = time.Now()
	for i := 0; i < N; i++ {
		tsq.Enqueue(i)
	}
	durInsTwoStack := time.Since(startIns)

	runtime.ReadMemStats(&memAfter)
	memTwoStack := memAfter.TotalAlloc - memBefore.TotalAlloc

	startDel = time.Now()
	for i := 0; i < N; i++ {
		tsq.Dequeue()
	}
	durDelTwoStack := time.Since(startDel)

	// Выводим результаты в виде таблицы
	fmt.Println("Реализация       | Вставка      | Извлечение   | Память (байт)")
	fmt.Println("-----------------+--------------+--------------+--------------")
	fmt.Printf("LinkedQueue      | %12v | %12v | %d\n",
		durInsLinked, durDelLinked, memLinked)
	fmt.Printf("TwoStackQueue    | %12v | %12v | %d\n",
		durInsTwoStack, durDelTwoStack, memTwoStack)
}