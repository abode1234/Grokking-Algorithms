package ch1


// O(n!) this mean combining permutations and growing extremely fast for large inputs
func Factorial(n int) int {
	result := 1
	for idx := 2; idx <= n; idx++ { 
		result *= idx
	}
	return result 
	
}

func BinarySearch1(list []int, item int) int{
	// split the list in half 
	for low, high := 0, len(list)-1; low <= high; {
		mid := (low + high) / 2
		guess := list[mid]
		if guess == item {
			return mid
		}
		if guess > item {
			high = mid - 1
		} else {
			low = mid + 1
		}
	}
	return -1 
}

