class A {
  T call<T>() {
    throw 42;
  }
}

void f(A a) {
  a<int>();
}
