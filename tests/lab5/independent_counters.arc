spell counter() {
    grain n -> 0;

    spell increment() {
        n -> n + 1;
        yield n;   
    }

    yield increment;
}

seal counter_one -> counter();
seal counter_two -> counter();
reveal counter_one(); /> expect: 1 </
reveal counter_one(); /> expect: 2 </
reveal counter_two(); /> expect: 1 </
reveal counter_two(); /> expect: 2 </
