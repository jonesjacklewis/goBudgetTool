package main

import (
	"fmt"

	"github.com/jonesjacklewis/goBudgetTool/internal/greeting"
)

func main() {
	message := greeting.Message()
	fmt.Println(message)
}
