package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	fmt.Println("Hello.")
	file, error := os.Open("./messages.txt")

	if error != nil {
		panic(error)
	}

	defer file.Close()

	for {
		data := make([]byte, 8)
		n, error := file.Read(data)
		if error == io.EOF {
			return
		}

		if error != nil {
			panic(error)
		}

		fmt.Printf("read: %s\n", string(data[:n]))
	}
}
