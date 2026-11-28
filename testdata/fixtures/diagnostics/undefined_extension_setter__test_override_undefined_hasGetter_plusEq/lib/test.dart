extension E on int {
  int get foo => 0;
}
f() {
  E(0).foo += 1;
}
