package main

import (
	"fmt"
	"runtime"
	"time"
)

func greet(name string) string {
	return "Hello, " + name + "! Go is working 🎉"
}

func main() {
	// 1. Basic output
	fmt.Println(greet("Rabiya"))

	// 2. Info about your Go install
	fmt.Println("Go version:", runtime.Version())
	fmt.Println("OS/Arch:   ", runtime.GOOS, "/", runtime.GOARCH)

	// 3. Variables and a loop
	sum := 0
	for i := 1; i <= 5; i++ {
		sum += i
	}
	fmt.Println("Sum of 1 to 5:", sum)

	// 4. A slice and a map
	languages := []string{"Go", "JavaScript", "Python"}
	for index, lang := range languages {
		fmt.Printf("%d: %s\n", index, lang)
	}

	scores := map[string]int{"Alice": 90, "Bob": 85}
	fmt.Println("Alice's score:", scores["Alice"])

	// 5. A goroutine (Go's concurrency feature)
	done := make(chan bool)
	go func() {
		time.Sleep(500 * time.Millisecond)
		fmt.Println("Hello from a goroutine!")
		done <- true
	}()
	<-done

	fmt.Println("All done ✅")
}