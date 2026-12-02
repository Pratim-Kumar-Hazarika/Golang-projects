package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Please rate our pizza aap")

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')

	if err != nil {
		fmt.Println(err)
	}
	///convert string to number + trim space
	numRating, err := strconv.ParseFloat(strings.TrimSpace(input), 64)

	fmt.Println("User input ====", numRating)
	fmt.Println("After addition =====", numRating+10)
}
