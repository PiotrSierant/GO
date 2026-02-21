package main

import (
	"fmt"

	"hello/calc"
	"hello/textutil"
)

type User struct {
	Name   string
	Age    int
	Active bool
}

func main() {
	fmt.Println("=== Go: zmienne, typy, pętle i funkcje ===")
	variablesDemo()
	typesDemo()
	loopsDemo()
	functionsDemo()
	modulesDemo()
}

func variablesDemo() {
	fmt.Println("\n--- 1) Zmienne: inicjalizacja i praca ---")

	var age int = 27
	city := "Kraków"

	var (
		isLearning bool    = true
		score      float64 = 98.5
	)

	const maxRetries = 3

	age++
	city = city + " (PL)"

	fmt.Printf("age=%d, city=%s, isLearning=%t, score=%.1f, maxRetries=%d\n", age, city, isLearning, score, maxRetries)

	fmt.Println("Najważniejsze zasady (zmienne):")
	fmt.Println("- Używaj := tylko wewnątrz funkcji.")
	fmt.Println("- Używaj var, gdy chcesz jawnie podać typ albo wartość zero.")
	fmt.Println("- Używaj const dla stałych, które nie mają się zmieniać.")
	fmt.Println("- Go nie pozwala na nieużywane zmienne.")
}

func typesDemo() {
	fmt.Println("\n--- 2) Typy: podstawy ---")

	var count int = 10
	price := 19.99
	isReady := true
	letter := 'G'

	user := User{Name: "Piotr", Age: 30, Active: true}

	var zeroInt int
	var zeroString string

	truncated := int(price)

	fmt.Printf("int=%d, float64=%.2f, bool=%t, rune=%c\n", count, price, isReady, letter)
	fmt.Printf("struct User=%+v\n", user)
	fmt.Printf("zero values -> int=%d, string=%q\n", zeroInt, zeroString)
	fmt.Printf("konwersja float64->int: %.2f -> %d\n", price, truncated)

	fmt.Println("Najważniejsze zasady (typy):")
	fmt.Println("- Go jest statycznie typowany: typ znany na etapie kompilacji.")
	fmt.Println("- Konwersje są jawne (np. int(x), float64(y)).")
	fmt.Println("- Każdy typ ma wartość zero.")
	fmt.Println("- Typy złożone (np. struct) grupują dane.")
}

func loopsDemo() {
	fmt.Println("\n--- 3) Pętle ---")

	fmt.Println("for klasyczny:")
	for i := 0; i < 3; i++ {
		fmt.Printf("i=%d ", i)
	}
	fmt.Println()

	numbers := []int{2, 4, 6, 8}
	sum := 0
	for _, n := range numbers {
		if n == 6 {
			continue
		}
		sum += n
	}
	fmt.Printf("range + continue, suma bez 6 = %d\n", sum)

	counter := 3
	fmt.Println("for jako while:")
	for counter > 0 {
		fmt.Printf("counter=%d ", counter)
		counter--
	}
	fmt.Println()

	fmt.Println("Najważniejsze zasady (pętle):")
	fmt.Println("- W Go jest jedna konstrukcja pętli: for.")
	fmt.Println("- range działa na slice, map, string, channel.")
	fmt.Println("- _ pomija nieużywaną wartość (np. indeks).")
	fmt.Println("- break przerywa pętlę, continue pomija iterację.")
}

func functionsDemo() {
	fmt.Println("\n--- 4) Funkcje ---")

	fmt.Printf("add(3, 5) = %d\n", add(3, 5))

	q, err := divide(10, 2)
	if err != nil {
		fmt.Println("divide error:", err)
	} else {
		fmt.Printf("divide(10, 2) = %.2f\n", q)
	}

	_, err = divide(10, 0)
	if err != nil {
		fmt.Println("divide(10, 0) ->", err)
	}

	a, b := swap("Go", "Lang")
	fmt.Printf("swap => %s %s\n", a, b)

	fmt.Printf("sumAll(1,2,3,4) = %d\n", sumAll(1, 2, 3, 4))

	fmt.Println("Najważniejsze zasady (funkcje):")
	fmt.Println("- Parametry i typ zwracany są jawne.")
	fmt.Println("- Funkcja może zwracać wiele wartości.")
	fmt.Println("- Błędy zwykle zwracamy jako ostatni wynik typu error.")
	fmt.Println("- Funkcje variadic używają ... (np. nums ...int).")
}

func modulesDemo() {
	fmt.Println("\n--- 5) Import/Export między pakietami ---")

	sum := calc.Add(7, 8)
	fmt.Printf("calc.Add(7, 8) = %d\n", sum)

	q, err := calc.Divide(20, 4)
	if err != nil {
		fmt.Println("calc.Divide error:", err)
	} else {
		fmt.Printf("calc.Divide(20, 4) = %.2f\n", q)
	}

	name := "piotr"
	fmt.Printf("textutil.Shout(%q) = %s\n", name, textutil.Shout(name))
	fmt.Printf("textutil.Initials(%q, %q) = %s\n", "Jan", "Kowalski", textutil.Initials("Jan", "Kowalski"))

	points := 10
	calc.IncrementByRef(&points)
	fmt.Printf("po calc.IncrementByRef(&points): %d\n", points)

	fmt.Println("Najważniejsze zasady (import/export):")
	fmt.Println("- Nazwa z wielkiej litery jest eksportowana (np. Add).")
	fmt.Println("- Nazwa z małej litery jest prywatna dla pakietu.")
	fmt.Println("- Import w tym module ma ścieżkę: nazwa_modułu/pakiet.")
	fmt.Println("- Przekazanie &x do funkcji pozwala modyfikować oryginał (wskaźnik).")
}

func add(a, b int) int {
	return a + b
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("dzielenie przez zero")
	}
	return a / b, nil
}

func swap(first, second string) (string, string) {
	return second, first
}

func sumAll(nums ...int) int {
	total := 0
	for _, number := range nums {
		total += number
	}
	return total
}
