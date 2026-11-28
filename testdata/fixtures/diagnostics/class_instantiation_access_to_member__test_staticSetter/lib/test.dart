class A<T> {
  static set i(int value) {}
}

void bar() {
  A<int>.i = 7;
}
