class A<X> {}

extension E on A<String> {
  static int get foo => 0;
}

void f() {
  A.foo;
}
