grain i -> 0;
ritual (; i < 3; i -> i + 1) { }
reveal i; /> expect: 3 </

grain n -> 0;
ritual (; n < 3;) n -> n + 1;
reveal n; /> expect: 3 </