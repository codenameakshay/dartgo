class A<T> {
  set i(int value) {}
}

void foo() {
  A<int>.i = 7;
}
