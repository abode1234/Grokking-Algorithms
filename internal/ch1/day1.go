package ch1

func SimpleSearch(list []int, item int) int {
	for i := 0; i < len(list); i++ { 
		if list[i] == item {
			return i 
		}
	}
	return -1 
}


func BinarySearch(list []int, item int) int{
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


// (Running time & Big O notation)


func SimpleSteps(n int) int { return n }

func BinarySteps(n int) (steps int) {
	for ; n > 0; n /= 2 { // the number of steps is the number of times we can divide n by 2 until it reaches 0
		steps++
	}
	return steps
}
// ignore the upper function, it is just for comparison purposes
func CountBinary(list []int, item int) (steps int) {
	for low, high := 0, len(list)-1; low <= high; {
		mid := (low + high) / 2
		guess := list[mid]
		steps++
		if guess == item {
			return steps
		}
		if guess > item {
			high = mid - 1
		} else {
			low = mid + 1
		}
	}
	return steps 
}
func Compare(list []int, item int) (simple, binary int){
	for i := range list {
		if list[i] == item {
			simple = i + 1
			break
		}
	}
	binary = CountBinary(list, item)
	return simple, binary
}

func FoldSteps(boxes int) (steps int) {
	current := 1
	for current < boxes {
		current *= 2
		steps++
	}
	return steps 
}


func WorstBinary(list []int) (worst int) {
	for low, high := 0, len(list)-1; low <= high; {
		mid := (low + high) / 2
		guess := list[mid]
		worst++
		if guess < list[len(list)-1] {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return  worst
}

func WorstByTrying(list []int) (worst int) {
	for _, v := range list {
		steps := CountBinary(list, v)
		if steps > worst {
			worst = steps
		}
	}
	return worst
}


func Digits(n int) (steps int) {
	for ; n > 0; n /= 10 {
		steps++
	}
	return steps
}





