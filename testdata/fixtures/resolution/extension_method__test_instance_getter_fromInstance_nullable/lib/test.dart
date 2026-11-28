extension E on int? {
  int get foo => 0;
}

f(int? a) {
  a.foo;
}
