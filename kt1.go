Задание 1

package main

import (
 "fmt"
)

func main() {
 var a, b float64
 var op string

 fmt.Print("Введите первое число: ")
 fmt.Scan(&a)

 fmt.Print("Введите второе число: ")
 fmt.Scan(&b)

 fmt.Print("Выберите операцию (+, -, *, /): ")
 fmt.Scan(&op)

 if op == "+" {
  fmt.Println("Результат:", a+b)
 } else if op == "-" {
  fmt.Println("Результат:", a-b)
 } else if op == "*" {
  fmt.Println("Результат:", a*b)
 } else if op == "/" {
  if b == 0 {
   fmt.Println("Ошибка: деление на ноль")
  } else {
   fmt.Println("Результат:", a/b)
  }
 } else {
  fmt.Println("Ошибка: неизвестная операция")
 }
}




Задание 2

package main

import (
 "bufio"
 "fmt"
 "os"
)

func main() {
 var s string

 fmt.Print("Введите строку: ")
 reader := bufio.NewReader(os.Stdin)
 s, _ = reader.ReadString('\n')

 // убираем символ переноса строки
 s = s[:len(s)-1]

 isPalindrome := true

 for i := 0; i < len(s)/2; i++ {
  if s[i] != s[len(s)-1-i] {
   isPalindrome = false
   break
  }
 }

 if isPalindrome {
  fmt.Println("Строка является палиндромом.")
 } else {
  fmt.Println("Строка не является палиндромом.")
 }
}


Задание 3

package main

import "fmt"

func main() {
 for i := 1; i <= 10; i++ {
  for j := 1; j <= 10; j++ {
   fmt.Printf("%2d x %2d = %3d\n", i, j, i*j)
  }
  fmt.Println()
 }
}


Задание 4

package main

import (
 "fmt"
 "math/rand"
 "time"
)

func main() {
 rand.Seed(time.Now().UnixNano())

 arr := make([]int, 10)
 sum := 0

 for i := 0; i < 10; i++ {
  arr[i] = rand.Intn(100) + 1
  sum += arr[i]
 }

 min, max := arr[0], arr[0]
 for _, v := range arr {
  if v < min {
   min = v
  }
  if v > max {
   max = v
  }
 }

 average := float64(sum) / float64(len(arr))

 fmt.Println("Массив:", arr)
 fmt.Println("Сумма:", sum)
 fmt.Println("Минимум:", min)
 fmt.Println("Максимум:", max)
 fmt.Printf("Среднее значение: %.2f\n", average)
}


Задание 5

package main

import (
 "fmt"
 "math/rand"
 "time"
)

func main() {
 rand.Seed(time.Now().UnixNano())
 secret := rand.Intn(100) + 1

 var guess int

 fmt.Println("Я загадал число от 1 до 100. Попробуй угадать!")

 for {
  fmt.Print("Введи число: ")
  fmt.Scan(&guess)

  if guess < secret {
   fmt.Println("Больше")
  } else if guess > secret {
   fmt.Println("Меньше")
  } else {
   fmt.Println("Поздравляю! Ты угадал число 🎉")
   break
  }
 }
}