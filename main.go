package main

import (
	"fmt"
	"strconv"
	"time"

	"gitlab.com/passakorn.t1/helloworld/animal"
	"gitlab.com/passakorn.t1/helloworld/kata"
	"gitlab.com/passakorn.t1/helloworld/todo"
)

func addInt(a, b int) int {
	return a + b
}

func fee(price, down, interest float64, installments int) float64 {
	financeAmt := price - down
	year := float64(installments) / 12
	return (financeAmt*interest*year + financeAmt) / float64(installments)
}

func reverse(list [4]int) [4]int {
	return [4]int{list[3], list[2], list[1], list[0]}
}

func primes(numbers []int) (primes []int) {
	for _, n := range numbers {
		ok := true
		for d := 2; d <= n/2; d++ {
			if n%d == 0 {
				ok = false
				break
			}
		}
		if ok {
			primes = append(primes, n)
		}
	}
	return
}

func add(a, b string) int {
	n1, err := strconv.Atoi(a)
	if err != nil {
		panic(err)
	}
	n2, err := strconv.Atoi(b)
	if err != nil {
		panic(err)
	}
	return n1 + n2
}

func f(p *int) {
	// x += 100
	fmt.Printf("%p %p %v\n", &p, p, *p)
	// fmt.Printf("%p %v\n", &x, x)
}

// first-class function
var fn = func(a, b int) int {
	return a + b
}

// higher-order function
func hof(fn func(a, b int) int) {}

// closure function
func c() func() int {
	n := 10
	fmt.Printf("%p\n", &n)
	return func() int {
		fmt.Printf("%p\n", &n)
		return n
	}
}

type Int int

func (i Int) toString() string {
	return strconv.Itoa(int(i))
}

var toString = Int.toString

type order interface {
	~int | float64 // underlying type int
}

// using generics
// but in reality, it's an interface. we not that need generics.
// pros: implement using same operator
// pros: much faster than using interface
func max[T order](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func plus() {
	fmt.Print("+")
}

func minus() {
	fmt.Print("-")
}

func main() {
	println("Hello", "Arise")
	println(addInt(1, 2))
	fmt.Printf("%.2f\n", fee(500000, 50000, 0.03, 48))
	list := [4]int{1, 3, 4, 2}
	fmt.Printf("list: %v, reversed: %v\n", list, reverse(list))
	_ = cap(list)

	numbers := []int{4, 5, 6, 7, 11, 21, 37}
	fmt.Printf("primes: %v\n", primes(numbers))

	// flag.Parse()
	// s := flag.Args()
	// fmt.Println(add(s[0], s[1]))

	fmt.Println(kata.ValidateThaiID("1234567890121"))
	fmt.Println(kata.ValidateThaiID("1234567890123"))

	var out []*int
	for i := 0; i < 3; i++ {
		i := i // fix issues of go1.20 and older
		out = append(out, &i)
	}
	fmt.Println("values:", *out[0], *out[1], *out[2])
	fmt.Println("addresses:", out[0], out[1], out[2])

	var x int
	p := &x
	fmt.Printf("%p %p %v\n", &p, p, *p)
	f(p)

	cf := c()
	fmt.Println(cf())
	// fmt.Println(cf())

	var i Int = 10
	fmt.Printf("%q\n", i.toString())
	fmt.Printf("%q\n", Int.toString(i))
	fmt.Printf("%q\n", toString(i))

	var t todo.Todo
	t.Add("task 0")
	t.Add("task 1")
	t.Add("task 2")
	fmt.Println(t.List())
	t.Update(2, "task 2 updated")
	fmt.Println(t.List())
	t.Delete(1)
	fmt.Println(t.List())
	t.Delete(0)
	fmt.Println(t.List())

	animal.MakeSound(animal.NewCat())
	animal.MakeSound(animal.NewDog())
	animal.MakeSound(animal.NewDragon())

	fmt.Println(max(100, 200))
	fmt.Println(max[int](100, 200)) // instantiation
	fmt.Println(max(100, 100.2))
	fmt.Println(max(Int(100), Int(102)))

	go func() {
		ch := time.Tick(time.Second)
		for range ch {
			plus()
		}
	}()
	go func() {
		ch := time.Tick(5 * time.Second)
		for range ch {
			minus()
		}
	}()
	time.Sleep(time.Minute)
}
