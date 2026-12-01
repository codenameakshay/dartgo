class C {
  void call() {}
}

void f(Object? x, C c) {
  if (x is Function?) {
    x ??= c;
  }
}
