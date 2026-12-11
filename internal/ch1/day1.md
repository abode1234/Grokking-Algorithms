# Day 1: Searching a List

## What the problem is about
The problem is about finding the position (index) of a number in a list of numbers. This is a classic problem in computer science, and it can be solved with different algorithms. Today I learned two of them: simple (linear) search and binary search.

## What I learned on the first day

Say I have a sorted list of the numbers from 1 to 100:

[1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100]

How do I find a number like 99?

## Simple (linear) search

First, I start with a simple linear search algorithm:

```go
func simpleSearch(list []int, item int) int {
	for i := 0; i < len(list); i++ {
		if list[i] == item {
			return i
		}
	}
	return -1
}
```

This checks each element one by one. `i++` moves to the next element (it does not remove anything from the list), and the loop continues until it finds the item or reaches the end of the list.
If the item is found, it returns its index in the list. If the item is not found, it returns -1.

In the worst case this takes O(n) time, where n is the number of elements in the list. To find 99, it needs 99 steps.

## Binary search

What if I need to find it faster than O(n)? I can use the binary search algorithm. Binary search only works if the list is sorted, which this one is.

Binary search works by repeatedly dividing the search interval in half. If the search item is less than the item in the middle of the interval, it narrows the interval to the lower half. Otherwise, it narrows it to the upper half. It repeats this until the item is found or the interval is empty.

```go
func BinarySearch(list []int, item int) int {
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
```

With this, I can find an item in O(log n) time, where n is the number of elements in the list. This is much faster than linear search, especially for large lists.
For 99 in this list, binary search takes only 6 steps (guesses: 50, 75, 88, 94, 97, 99). For a list of 100 items it never needs more than 7 steps, because log2(100) ≈ 6.64.

## How I think binary search works, and how I turned the idea into code

### First step
I need to know whether the item I am searching for is closer to the start or the end of the list.
To find out, I start searching in the middle of the list.
I take the middle item as my guess and compare it with the item I am searching for.
If the guess is equal to the item, I found it, and I return its index in the list.

### Second step
If the guess is greater than the item I am searching for, I narrow the search to the lower half of the list: I set `high` to `mid - 1` and repeat the process.

### Third step
If the guess is less than the item I am searching for, I narrow the search to the upper half of the list: I set `low` to `mid + 1` and repeat the process.

I keep repeating these steps until I find the item, or until `low` becomes greater than `high`. That means the item is not in the list, so I return -1.
