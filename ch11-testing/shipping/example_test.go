package shipping

import "fmt"

func ExampleFee() {
	fee, err := Fee(3000)
	fmt.Println(fee, err)
	// Output: 500 <nil>
}
