void foo<T>(T a) {}

void bar() {
  var fn = foo;
  fn.call<int>;
}
