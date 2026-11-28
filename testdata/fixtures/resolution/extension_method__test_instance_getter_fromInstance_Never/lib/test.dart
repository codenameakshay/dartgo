extension E on Never {
  int get foo => 0;
}

f(Never a) {
  a.foo;
}
