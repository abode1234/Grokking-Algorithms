# Day 2: The Math Behind Big O

On day 1 I wrote code for O(log n), O(n) and O(n log n). Today I want to understand the math behind each running time, and why they grow so differently.

## 1. Exponents: multiplying the same number again and again

An exponent says how many times to multiply a number by itself:

- 2³ = 2 × 2 × 2 = 8
- 2⁴ = 2 × 2 × 2 × 2 = 16
- 10³ = 10 × 10 × 10 = 1,000

Every time the exponent goes up by 1, the result **doubles** (for base 2). That is exactly what `FoldSteps` does: each fold doubles the boxes.

| Folds (exponent) | 0 | 1 | 2 | 3 | 4  | 5  | 6  | 7   |
|------------------|---|---|---|---|----|----|----|-----|
| Boxes (2^folds)  | 1 | 2 | 4 | 8 | 16 | 32 | 64 | 128 |

## 2. Logarithms: the opposite of exponents

A logarithm asks the opposite question: **"how many times do I multiply 2 to reach this number?"**

- log₂(8) = 3, because 2³ = 8
- log₂(16) = 4, because 2⁴ = 16
- log₁₀(1,000) = 3, because 10³ = 1,000

Another way to see it: **how many times can I divide n by 2 until I reach 1?**
That is exactly what binary search does: every guess throws away half of the list.

```
100 → 50 → 25 → 12 → 6 → 3 → 1     (7 numbers = 7 guesses)
```

Each number in that chain is one guess, so binary search on 100 items needs at most 7 guesses (`BinarySteps(100)` also returns 7). Another way to check: 2⁶ = 64 is too small to cover 100 items, but 2⁷ = 128 is big enough.

In code, "divide by 2 until nothing is left" is `BinarySteps`, and "divide by 10 until nothing is left" is `Digits`:

```go
for ; n > 0; n /= 2 { steps++ }   // log₂ n  → BinarySteps
for ; n > 0; n /= 10 { steps++ }  // log₁₀ n → Digits
```

**In Big O, "log" always means log₂** unless it says otherwise. And the base does not change the Big O: log₂ n and log₁₀ n differ only by a constant factor (about 3.32), so both are O(log n).

### Why log n is so good

When n doubles, log n only goes up by **1**:

| n                | 100 | 1,000 | 1,000,000 | 1,000,000,000 |
|------------------|-----|-------|-----------|---------------|
| log₂ n (rounded up) | 7   | 10    | 20        | 30            |

A billion items, and binary search needs only 30 guesses.

## 3. The five running times, one by one

### O(log n): cut the problem in half each step
The work shrinks by half each step. Example: binary search, `Digits`.

### O(n): touch every item once
One loop over the list. If the list doubles, the work doubles. Example: simple search.

```go
for i := 0; i < len(list); i++ { ... }   // n steps
```

### O(n log n): do a log n job, n times
A loop of n, and inside it something that costs log n. Example: `WorstByTrying`, which runs a binary search (log n) for every element (n):

```go
for _, v := range list {          // n times
	steps := CountBinary(list, v) // log n each
}
```

n × log n = O(n log n). Fast sorting algorithms (like quicksort, later in the book) are also n log n.

### O(n²): a loop inside a loop
For every item, look at every item again: n × n = n². Example: comparing every pair in a list.

```go
for i := 0; i < n; i++ {
	for j := 0; j < n; j++ { ... }  // n × n steps
}
```

### O(n!): try every possible order
n! ("n factorial") means multiplying all the numbers from 1 to n:

- 3! = 1 × 2 × 3 = 6
- 4! = 1 × 2 × 3 × 4 = 24
- 5! = 1 × 2 × 3 × 4 × 5 = 120

Why does n! count orders? Say I want to visit 3 cities: A, B and C.

- For the 1st city I have **3** choices.
- For the 2nd city, **2** are left.
- For the 3rd city, only **1** is left.

3 × 2 × 1 = 6 possible routes:

```
ABC  ACB  BAC  BCA  CAB  CBA
```

This is the **traveling salesperson problem**: to find the shortest route for sure, you have to check every order, and there are n! of them. With 10 cities that is 3,628,800 routes. With 20 cities it is about 2.4 quintillion.

## 4. All five side by side

Approximate number of steps:

| n     | O(log n) | O(n)  | O(n log n) | O(n²)     | O(n!)                    |
|-------|----------|-------|------------|-----------|--------------------------|
| 10    | 3.3      | 10    | 33         | 100       | 3,628,800                |
| 100   | 6.6      | 100   | 664        | 10,000    | a number with 158 digits |
| 1,000 | 10       | 1,000 | 9,966      | 1,000,000 | a number with 2,568 digits |

This is why the book orders them from fastest to slowest:

O(log n) → O(n) → O(n log n) → O(n²) → O(n!)

## 5. My Factorial function

```go
func Factorial(n int) int {
	result := 1
	for idx := 2; idx <= n; idx++ {
		result *= idx
	}
	return result
}
```

`Factorial(4)` = 1 × 2 × 3 × 4 = 24.

**Careful, two things I learned here:**

1. **This function is O(n), not O(n!).** It computes the *number* n!, but the loop only runs n times. An O(n!) algorithm is one that does n! *steps*, like checking every route in the traveling salesperson problem. Computing the value n! and doing n! steps are different things.

2. **`int` overflows after 20!.** In Go, `int` is 64-bit and its maximum is 9,223,372,036,854,775,807.
   - 20! = 2,432,902,008,176,640,000 fits.
   - 21! = 51,090,942,171,709,440,000 is too big, so `Factorial(21)` returns a wrong number without any error.

   That alone shows how fast n! grows: 21 is a small n, but n! is already too big for a 64-bit number.

## Summary

| Big O      | The math            | The idea                            | My code           |
|------------|---------------------|-------------------------------------|-------------------|
| O(log n)   | how many halvings   | throw away half each step           | `BinarySearch`, `Digits` |
| O(n)       | n                   | look at every item once             | `SimpleSearch`    |
| O(n log n) | n × log n           | a log n job for every item          | `WorstByTrying`   |
| O(n²)      | n × n               | a loop inside a loop                | (not yet)         |
| O(n!)      | 1 × 2 × … × n       | try every possible order            | (not yet; `Factorial` only computes the number) |
