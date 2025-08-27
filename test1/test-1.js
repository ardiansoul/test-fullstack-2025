function calculateFactorial(n) {
  if (typeof n !== "number" || n < 0 || !Number.isInteger(n)) {
    throw new Error("Input must be a non-negative integer.");
  }

  if (n === 0) {
    return 1;
  }

  let factorial = 1;
  for (let i = 1; i <= n; i++) {
    factorial *= i;
  }
  return factorial / Math.pow(2, n);
}

console.log(calculateFactorial(5)); // Output: 3.75
