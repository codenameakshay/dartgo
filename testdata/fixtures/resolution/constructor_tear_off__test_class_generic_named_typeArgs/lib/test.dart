class A<T> {
  A.foo();
}

void bar() {
  A<int>.foo<int>;
}
