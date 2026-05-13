package main

import (
	"fmt"

	"github.com/yuyoudong/GoUtils/utilities"
)

func main() {
	// create sonyflake ID
	a, _ := utilities.GetUniqueID()
	fmt.Println(a)
}
