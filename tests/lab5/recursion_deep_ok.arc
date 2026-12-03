spell count(grain n) {
    when (n == 0) yield 0;
    yield 1 + count(n - 1);
}
reveal count(500); /> expect: 500 </