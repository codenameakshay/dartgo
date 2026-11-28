class A<X> {}

typedef T<Y> = A<Y>;

extension E on T<String> {
  static void set foo(int value) {}
}

void f() {
  A.foo = 0;
}
