package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	dir := flag.String("dir", "/Users/monishramj", "")
	fmt.Println(*dir)
	flag.Parse()

	listFiles(*dir)
}

func listFiles(dir string) {
	root, err := os.ReadDir(dir)
	if err != nil {
		log.Fatal(err)
	}

	for _, e := range root {
		if e.IsDir() {
			fmt.Println(e.Name() + " is dir")
		} else {
			fmt.Println(e.Name())
		}
	}
}
