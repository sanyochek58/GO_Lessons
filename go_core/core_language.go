// package main

// import "fmt"

// func main() {
// 	fmt.Println("Hello, World!")
// 	fmt.Println("Hello, golang!")
// 	fmt.Println("Hello, Java!")
// 	fmt.Println("Hello, Alex, u are new go developer!")

// 	var hello string
// 	hello = "Hello, Alex, u are new go developer!"
// 	fmt.Println(hello)

// 	age := 30
// 	fmt.Println(age)

// 	var a int8 = -1
// 	var b uint8 = 2
// 	var c byte = 3 // byte - синоним типа uint8
// 	var d int16 = -4
// 	var f uint16 = 5
// 	var g int32 = -6
// 	var h rune = -7 // rune - синоним типа int32
// 	var j uint32 = 8
// 	var k int64 = -9
// 	var l uint64 = 10
// 	var m int = 102
// 	var n uint = 105

// 	fmt.Println("a: ", a)
// 	fmt.Println("b: ", b)
// 	fmt.Println("c: ", c)
// 	fmt.Println("d: ", d)
// 	fmt.Println("f: ", f)
// 	fmt.Println("g: ", g)
// 	fmt.Println("h: ", h)
// 	fmt.Println("j: ", j)
// 	fmt.Println("k: ", k)
// 	fmt.Println("l: ", l)
// 	fmt.Println("m: ", m)
// 	fmt.Println("n: ", n)

// 	var pi float64 = 3.14
// 	var e float64 = 2.7

// 	fmt.Println("pi: ", pi)
// 	fmt.Println("e: ", e)

// 	isActive := true
// 	fmt.Println("isActive: ", isActive)
// 	isAdmin := false
// 	fmt.Println("isAdmin: ", isAdmin)

// 	var name string = "Hello Go"
// 	fmt.Println("name: ", name)

// 	var age_p = 41
// 	var isEnabled = false
// 	var message = "Hello"
// 	var koef = 1.2

// 	fmt.Printf("age type: %T\n", age_p)
// 	fmt.Printf("isEnabled type: %T\n", isEnabled)
// 	fmt.Printf("message type: %T\n", message)
// 	fmt.Printf("koef type: %T\n", koef)

// 	var (
// 		xy int     = 10
// 		yz float64 = 20.5
// 		zv string  = "Golang"
// 	)
// 	fmt.Println("xy: ", xy)
// 	fmt.Println("yz: ", yz)
// 	fmt.Println("zv: ", zv)

// 	xy /= 5

// 	fmt.Println("xy after division: ", xy)

// 	var numbers []int = []int{1, 2, 3, 4, 5}
// 	fmt.Println("numbers: ", numbers)

// 	var num [5]int = [5]int{10, 20, 30, 40, 50}
// 	fmt.Println("num: ", num)

// 	var ks = [...]int{100, 200, 300, 400, 500}
// 	fmt.Println("ks: ", ks)

// 	colors := [3]string{2: "red", 1: "green", 0: "blue"}
// 	fmt.Println("colors: ", colors[2])

// 	num_num := [][]int{{1, 2, 3}, {4, 5, 6}}
// 	fmt.Println("num_num: ", num_num)
// 	fmt.Println("num_num[1][2]: ", len(num_num))

// 	nums := [5]int{10, 20, 30, 40, 50}
// 	nums1 := nums

// 	nums1[1] = 100
// 	fmt.Println("nums: ", nums)
// 	fmt.Println("nums1: ", nums1)

// 	ak := 80
// 	ap := 90
// 	if ak > ap {
// 		fmt.Println("ak is greater than ap")
// 	} else {
// 		fmt.Println("ak is less than or equal to ap")
// 	}

// 	amp := 7
// 	switch amp {
// 	case 1:
// 		fmt.Println("amp is 1")
// 	case 7:
// 		fmt.Println("amp is 7")
// 	default:
// 		fmt.Println("amp is neither 1 nor 7")
// 	}

// 	switch amp - 6 {
// 	case 1:
// 		fmt.Println("amp is 1")
// 	case 7:
// 		fmt.Println("amp is 7")
// 	default:
// 		fmt.Println("amp is neither 1 nor 7")
// 	}

// 	switch amp {
// 	case 1:
// 		fmt.Println("amp is 1")
// 		fallthrough // продолжает выполнение следующего кейса
// 	case 7:
// 		fmt.Println("amp is 7")
// 	default:
// 		fmt.Println("amp is neither 1 nor 7")
// 	}

// 	for i := 1; i <= 5; i++ {
// 		fmt.Println("i: ", i*i)
// 	}

// 	for i := 1; i <= 9; i++ {
// 		for j := 1; j <= 9; j++ {
// 			fmt.Printf("%d\t", i*j)
// 		}
// 		fmt.Println()
// 	}

// 	str := "Hello"
// 	for index, char := range str {
// 		fmt.Printf("Index: %d, Character: %c\n", index, char)
// 	}

// 	users := [3]string{"Alice", "Bob", "Charlie"}

// 	for index, value := range users {
// 		fmt.Printf("Index: %d, Value: %s\n", index, value)
// 	}

// OuterLoop:
// 	for i := 1; i <= 3; i++ {
// 		for j := 1; j <= 3; j++ {
// 			if i*j%2 == 0 {
// 				break OuterLoop
// 			}
// 			fmt.Printf("i: %d, j: %d, i*j: %d\n", i, j, i*j)
// 		}
// 	}
// 	fmt.Println("End of program")

// }
