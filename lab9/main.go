package main

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/rand"
	"time"
)

// ===================== RIPEMD-160: РЕАЛИЗАЦИЯ С НУЛЯ =====================

// Начальные значения регистров (magic initialization constants из спецификации)
var h0 = [5]uint32{
	0x67452301, 0xEFCDAB89, 0x98BADCFE, 0x10325476, 0xC3D2E1F0,
}

// Константы для левой ветки (K_L) — по раундам
var kL = [5]uint32{0x00000000, 0x5A827999, 0x6ED9EBA1, 0x8F1BBCDC, 0xA953FD4E}

// Константы для правой ветки (K_R) — по раундам
var kR = [5]uint32{0x50A28BE6, 0x5C4DD124, 0x6D703EF3, 0x7A6D76E9, 0x00000000}

// Порядок выборки слов сообщения для левой ветки (по раундам, 16 шагов каждый)
var rL = [80]int{
	0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15,
	7, 4, 13, 1, 10, 6, 15, 3, 12, 0, 9, 5, 2, 14, 11, 8,
	3, 10, 14, 4, 9, 15, 8, 1, 2, 7, 0, 6, 13, 11, 5, 12,
	1, 9, 11, 10, 0, 8, 12, 4, 13, 3, 7, 15, 14, 5, 6, 2,
	4, 0, 5, 9, 7, 12, 2, 10, 14, 1, 3, 8, 11, 6, 15, 13,
}

// Порядок выборки слов для правой ветки
var rR = [80]int{
	5, 14, 7, 0, 9, 2, 11, 4, 13, 6, 15, 8, 1, 10, 3, 12,
	6, 11, 3, 7, 0, 13, 5, 10, 14, 15, 8, 12, 4, 9, 1, 2,
	15, 5, 1, 3, 7, 14, 6, 9, 11, 8, 12, 2, 10, 0, 4, 13,
	8, 6, 4, 1, 3, 11, 15, 0, 5, 12, 2, 13, 9, 7, 10, 14,
	12, 15, 10, 4, 1, 5, 8, 7, 6, 2, 13, 14, 0, 3, 9, 11,
}

// Величины циклического сдвига влево для левой ветки
var sL = [80]uint{
	11, 14, 15, 12, 5, 8, 7, 9, 11, 13, 14, 15, 6, 7, 9, 8,
	7, 6, 8, 13, 11, 9, 7, 15, 7, 12, 15, 9, 11, 7, 13, 12,
	11, 13, 6, 7, 14, 9, 13, 15, 14, 8, 13, 6, 5, 12, 7, 5,
	11, 12, 14, 15, 14, 15, 9, 8, 9, 14, 5, 6, 8, 6, 5, 12,
	9, 15, 5, 11, 6, 8, 13, 12, 5, 12, 13, 14, 11, 8, 5, 6,
}

// Величины сдвига для правой ветки
var sR = [80]uint{
	8, 9, 9, 11, 13, 15, 15, 5, 7, 7, 8, 11, 14, 14, 12, 6,
	9, 13, 15, 7, 12, 8, 9, 11, 7, 7, 12, 7, 6, 15, 13, 11,
	9, 7, 15, 11, 8, 6, 6, 14, 12, 13, 5, 14, 13, 13, 7, 5,
	15, 5, 8, 11, 14, 14, 6, 14, 6, 9, 12, 9, 12, 5, 15, 8,
	8, 5, 12, 9, 12, 5, 14, 6, 8, 13, 6, 5, 15, 13, 11, 11,
}

// rotl32 выполняет циклический сдвиг влево 32-битного числа на n позиций
func rotl32(x uint32, n uint) uint32 {
	return (x << n) | (x >> (32 - n))
}

// Булевы функции f для каждого раунда (0..4).
// Каждая из 5 функций выбирает биты по-разному, обеспечивая нелинейность.
func f(j int, x, y, z uint32) uint32 {
	switch {
	case j < 16:
		return x ^ y ^ z // XOR
	case j < 32:
		return (x & y) | (^x & z) // выбор: если бит x=1, берём y, иначе z
	case j < 48:
		return (x | ^y) ^ z
	case j < 64:
		return (x & z) | (y & ^z)
	default:
		return x ^ (y | ^z)
	}
}

// ripemd160Block обрабатывает один 512-битный (64-байтный) блок сообщения.
// Обновляет массив state[5] — текущее состояние хеша.
// RIPEMD-160 уникален тем, что обрабатывает блок двумя параллельными ветками
// (левая и правая), результаты которых объединяются в конце.
func ripemd160Block(state *[5]uint32, block []byte) {
	// Разбиваем блок на 16 слов по 4 байта (little-endian)
	var x [16]uint32
	for i := 0; i < 16; i++ {
		x[i] = binary.LittleEndian.Uint32(block[i*4 : i*4+4])
	}

	// Инициализируем рабочие переменные для двух веток
	al, bl, cl, dl, el := state[0], state[1], state[2], state[3], state[4]
	ar, br, cr, dr, er := state[0], state[1], state[2], state[3], state[4]

	// 80 шагов (5 раундов по 16 шагов) для каждой ветки
	for j := 0; j < 80; j++ {
		round := j / 16

		// Левая ветка
		tl := al + f(j, bl, cl, dl) + x[rL[j]] + kL[round]
		tl = rotl32(tl, sL[j]) + el
		al = el
		el = dl
		dl = rotl32(cl, 10) // фиксированный сдвиг cl на 10 бит
		cl = bl
		bl = tl

		// Правая ветка (зеркальные функции: f(79-j,...) вместо f(j,...))
		tr := ar + f(79-j, br, cr, dr) + x[rR[j]] + kR[round]
		tr = rotl32(tr, sR[j]) + er
		ar = er
		er = dr
		dr = rotl32(cr, 10)
		cr = br
		br = tr
	}

	// Финальное сложение: объединяем левую и правую ветки с предыдущим состоянием.
	// Циклическая перестановка — каждый регистр получает вклад от обеих веток.
	t := state[1] + cl + dr
	state[1] = state[2] + dl + er
	state[2] = state[3] + el + ar
	state[3] = state[4] + al + br
	state[4] = state[0] + bl + cr
	state[0] = t
}

// RIPEMD160 вычисляет хеш RIPEMD-160 для произвольного сообщения.
// Возвращает 20-байтный (160-битный) дайджест.
func RIPEMD160(msg []byte) [20]byte {
	state := h0 // копия начальных значений

	// Padding по стандарту: добавляем бит 1 (0x80), нули, и длину в битах (little-endian)
	origLen := len(msg)
	bitLen := uint64(origLen) * 8

	// Добавляем 0x80
	msg = append(msg, 0x80)

	// Добиваем нулями до длины ≡ 56 (mod 64) — оставляем 8 байт для длины
	for len(msg)%64 != 56 {
		msg = append(msg, 0x00)
	}

	// Добавляем длину исходного сообщения в битах (64-бит, little-endian)
	var lenBuf [8]byte
	binary.LittleEndian.PutUint64(lenBuf[:], bitLen)
	msg = append(msg, lenBuf[:]...)

	// Обрабатываем каждый 64-байтный блок
	for i := 0; i < len(msg); i += 64 {
		ripemd160Block(&state, msg[i:i+64])
	}

	// Собираем финальный хеш из 5 регистров (little-endian)
	var digest [20]byte
	for i := 0; i < 5; i++ {
		binary.LittleEndian.PutUint32(digest[i*4:], state[i])
	}
	return digest
}

// hashHex вычисляет RIPEMD-160 и возвращает hex-строку
func hashHex(s string) string {
	d := RIPEMD160([]byte(s))
	return hex.EncodeToString(d[:])
}

// ===================== ТЕСТОВЫЕ УТИЛИТЫ =====================

// randomString генерирует случайную строку длины n из ASCII букв и цифр
func randomString(n int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

// mutateString изменяет count случайных символов в строке
func mutateString(s string, count int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := []byte(s)
	// Выбираем count уникальных позиций для замены
	positions := rand.Perm(len(b))[:count]
	for _, pos := range positions {
		// Заменяем на другой символ (гарантированно отличающийся)
		for {
			newChar := charset[rand.Intn(len(charset))]
			if newChar != b[pos] {
				b[pos] = newChar
				break
			}
		}
	}
	return string(b)
}

// longestCommonSubstring ищет максимальную длину общей подстроки двух строк
func longestCommonSubstring(a, b string) int {
	maxLen := 0
	for i := 0; i < len(a); i++ {
		for j := 0; j < len(b); j++ {
			l := 0
			for i+l < len(a) && j+l < len(b) && a[i+l] == b[j+l] {
				l++
			}
			if l > maxLen {
				maxLen = l
			}
		}
	}
	return maxLen
}

// ===================== MAIN: ТЕСТЫ =====================

func main() {
	rand.Seed(time.Now().UnixNano())

	// Проверка корректности: тестовый вектор из спецификации
	// RIPEMD-160("") = 9c1185a5c5e9fc54612808977ee8f548b2258d31
	testHash := hashHex("")
	fmt.Println("=== Лабораторная работа №9: RIPEMD-160 ===")
	fmt.Println()
	fmt.Printf("Проверка: RIPEMD-160(\"\") = %s\n", testHash)
	if testHash == "9c1185a5c5e9fc54612808977ee8f548b2258d31" {
		fmt.Println("✓ Корректно!")
	} else {
		fmt.Println("✗ ОШИБКА!")
	}
	fmt.Printf("RIPEMD-160(\"abc\") = %s\n", hashHex("abc"))
	fmt.Println()

	// ==================== ТЕСТ 1: Лавинный эффект ====================
	// 1000 пар строк по 128 символов, отличающихся на 1,2,4,8,16 символов.
	// Сравниваем хеши пар — ищем максимальную длину общей подстроки.

	fmt.Println("=== Тест 1: Лавинный эффект (128 символов, 1000 пар) ===")
	diffs := []int{1, 2, 4, 8, 16}

	for _, d := range diffs {
		maxCommon := 0
		sumCommon := 0

		for i := 0; i < 1000; i++ {
			original := randomString(128)
			modified := mutateString(original, d)

			h1 := hashHex(original)
			h2 := hashHex(modified)

			lcs := longestCommonSubstring(h1, h2)
			if lcs > maxCommon {
				maxCommon = lcs
			}
			sumCommon += lcs
		}

		avgCommon := float64(sumCommon) / 1000.0
		fmt.Printf("  Отличий: %2d | Макс. общая подстрока: %d | Средняя: %.2f\n",
			d, maxCommon, avgCommon)
	}
	fmt.Println()

	// ==================== ТЕСТ 2: Поиск коллизий ====================
	// N = 10^2..10^6 хешей случайных строк по 256 символов, ищем дубликаты.

	fmt.Println("=== Тест 2: Поиск коллизий (строки 256 символов) ===")
	fmt.Printf("%-12s %-20s\n", "N", "Коллизии")

	for i := 2; i <= 6; i++ {
		n := 1
		for j := 0; j < i; j++ {
			n *= 10
		}

		seen := make(map[string]int, n)
		collisions := 0

		for k := 0; k < n; k++ {
			s := randomString(256)
			h := hashHex(s)
			if count, exists := seen[h]; exists {
				if count == 1 {
					collisions++ // первый дубликат этого хеша
				}
				seen[h] = count + 1
			} else {
				seen[h] = 1
			}
		}

		if collisions == 0 {
			fmt.Printf("%-12d Нет коллизий\n", n)
		} else {
			fmt.Printf("%-12d %d коллизий\n", n, collisions)
		}
	}
	fmt.Println()

	// ==================== ТЕСТ 3: Скорость от размера входных данных ====================
	// 1000 хешей для строк длины 64, 128, 256, 512, 1024, 2048, 4096, 8192.

	fmt.Println("=== Тест 3: Скорость хеширования от длины строки ===")
	lengths := []int{64, 128, 256, 512, 1024, 2048, 4096, 8192}

	fmt.Printf("%-10s %-20s %-15s\n", "Длина", "Всего (1000 хешей)", "Среднее / хеш")

	for _, l := range lengths {
		// Генерируем 1000 случайных строк заранее
		strings := make([]string, 1000)
		for k := range strings {
			strings[k] = randomString(l)
		}

		start := time.Now()
		for _, s := range strings {
			RIPEMD160([]byte(s))
		}
		elapsed := time.Since(start)

		avg := elapsed / 1000
		fmt.Printf("%-10d %-20v %-15v\n", l, elapsed, avg)
	}
}