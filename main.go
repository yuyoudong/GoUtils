package main

import (
	"fmt"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoUtils/utilities"
)

func main() {
	// create sonyflake ID
	a, _ := utilities.GetUniqueID()
	fmt.Println(a)
}
