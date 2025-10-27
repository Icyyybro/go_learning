package main

import "fmt"

func main() {
    for i := 0; i < 3; i++ {
        for j := 0; j < 3; j++ {
            if i == 1 && j == 1 {
                goto Exit // 直接跳出双层循环
            }
            fmt.Println("i =", i, "j =", j)
        }
    }

Exit:
    fmt.Println("Exited loops")
}