extension E on int {
  set s(int i) {}
}
f() {
  E(3)..s = 1..s = 2;
}
