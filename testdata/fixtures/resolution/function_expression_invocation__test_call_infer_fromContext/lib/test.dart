class A {
  T call<T>() {
    throw 42;
  }
}

void f(A a, int context) {
  context = a();
}
