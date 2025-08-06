package main

import "fmt"
type order struct {
	id string
	amount int
	status string

}

func processInt() func(a int) int {
	return  func(a int) int {
		return a + 1
	}
}

func (o *order) changeStatus(status string) {
	o.status = status
}

func main() {
	newProcess := processInt()
    fmt.Println("New Value: ", newProcess(5))	
	myOrder := order{
		id: "1",
		// amount: 300,
		status: "paid",
	}

	myOrder.changeStatus("confirmed")


	fmt.Println(myOrder)


	// for i := 0; i <=5; i++  {
	// 	fmt.Println(i)
	// }

	// var nums [4]int 

	// arr := make([]int, 0) 

	// nums = append(nums, 12)
	// nums = append(nums, 22)

	// newobj := make(map[string]string)

	// newobj["a"] = "apple"
	// newobj["t"] = "test"

	// delete(newobj, "t")


	// if(newobj["t"] == "") {
	// 	fmt.Println("Value not present")
	// } else {
	// fmt.Println(newobj["t"])
	// }

	// nums :=  []int{1, 2,3 }

	// for i, num := range nums {
	// 	fmt.Println(i, num)
	// }

	// test()

}