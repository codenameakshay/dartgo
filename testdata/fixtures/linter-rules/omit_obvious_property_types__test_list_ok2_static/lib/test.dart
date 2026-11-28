class A {
  static List<Object> a = [1, foo(2), 3];
}

List<X> foo<X>(X x) => [x];
