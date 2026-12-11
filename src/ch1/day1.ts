
export function simpleSearch(list: number[], item: number): number {
    for (let idx = 0; idx < list.length; idx++) {
        if (list[idx] === item) {
            return idx;
        }
    }
    return -1;
}


export function binarySearch(list: number[], item: number): number {
    let low = 0;
    let high = list.length - 1;

    while (low <= high) {
        const mid = (low + high) / 2;
        const guess = list[mid]!;
        if (guess === item) {
            return mid;
        } else if (guess < item) {
            low = mid + 1;
        } else {
            high = mid - 1;
        }
    }
    return -1;
}
export function counrbinary(list: number[], item: number): number {
    let low = 0;
    let high = list.length - 1;
    let step = 0
    while (low <= high) {
        const mid = (low + high) / 2;
        const guess = list[mid]!;
        step++
        if (guess === item) {
            return step;
        } else if (guess < item) {
            low = mid + 1;
        } else {
            high = mid - 1;
        }
    }
    return step;
}
export function compare(list: number[], item: number): [simple: number, binary: number] {
  const simple = list.indexOf(item) + 1;
  const binary = counrbinary(list, item);
  return [simple, binary];
}
