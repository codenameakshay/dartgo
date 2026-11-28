class C {
  @deprecated
  void call() {}
}

void f(C c) => c();
