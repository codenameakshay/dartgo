extension E on int {
  set foo(int _) {}
}
f() {
  E(0).foo += 1;
}
