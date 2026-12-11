import {binarySearch, compare, simpleSearch} from './ch1/day1.ts'


function inittializeApp() {
    console.log( "Resulte of search number 3 in array [1, 2, 3, 4, 5] index:  \n", simpleSearch([1, 2, 3, 4, 5], 3));
    console.log( "Resulte of binary search number 3 in array [1, 2, 3, 4, 5] index:  \n", binarySearch([1, 2, 3, 4, 5], 3));

    for (const n of [100, 1_000, 1_000_000]) {
        const list = Array.from({ length: n }, (_, i) => i + 1);

        const [simple, binary] = compare(list, n);
        console.log(n, simple, binary);
    }
}

inittializeApp()
