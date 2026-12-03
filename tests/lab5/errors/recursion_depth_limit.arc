spell down(grain n) {
    yield down(n + 1);
}
down(0); /> expect runtime error: maximum call depth </