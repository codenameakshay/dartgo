extension E on int {
  set foo(int _) {}
}

f(int? a) {
  a?.foo = 1;
}
