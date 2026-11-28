extension E on Never {
  void foo() {}
}

f(Never a) {
  a.foo();
}
