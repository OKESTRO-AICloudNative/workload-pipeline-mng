package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"time"
)

var (
	// read path
	DATA_PATH = ""

	// write path
	TMP_PATH = ""
)

func init() {

	TMP_PATH = "/home/aimsa/tmp"
	DATA_PATH = "/home/aimsa/dataset"
}

func check(e error) {
	if e != nil {
		panic(e.Error())
	}
}

func main() {

	log.Println("== Starting program... ==")

	time.Sleep(5 * time.Second)

	file, err := os.Open(DATA_PATH + "/" + "input.txt")
	if err != nil {
		log.Fatalf("[Error] file open.: %v", err)
	}
	defer file.Close()

	// read each line using Scanner
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line) // print each line

		time.Sleep(2 * time.Second)
	}

	// take error.
	// panic("=====ERROR===== T.T")

	// check error during scanning.
	if err := scanner.Err(); err != nil {
		log.Fatalf("[Error] During scanning.: %v", err)
	}

	log.Println("== End program... ==")
}
