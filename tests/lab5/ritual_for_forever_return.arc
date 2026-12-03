spell firstOver(grain limit) {
    grain i -> 0;
    ritual (;;) {
        when (i * i > limit) {
            yield i;
        }
        i -> i + 1;
    }
}
reveal firstOver(50); /> expect: 8 </