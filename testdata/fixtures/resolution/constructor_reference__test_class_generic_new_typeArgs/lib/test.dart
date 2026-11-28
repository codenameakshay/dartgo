class A<T> {
  A.new();
}

void bar() {
  A<int>.new<int>;
}
