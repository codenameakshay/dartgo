class A<T> {
  A();
}

void bar() {
  A<int>.new.runtimeType;
}
