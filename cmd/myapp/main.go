package main

import (
	"fmt"
	"log"
	"src/readfiles"
)

func main() {
	fPath := "../../data/text.txt"
	data, err := readfiles.ReadFiles(fPath)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(data)
}
