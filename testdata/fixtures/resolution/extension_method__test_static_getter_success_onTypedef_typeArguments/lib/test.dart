class A<X> {}

typedef T<Y> = A<Y>;

extension E on T<String> {
  static int get foo => 0;
}

void f() {
  T.foo;
}
