grain sum -> 0;
ritual (grain i -> 0; i < 4; i -> i + 1) {
  sum -> sum + i;
}
reveal sum; /> expect: 6 </