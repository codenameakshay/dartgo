void f(Object? x) {
  if (x case int a || [final int a] when a > 0) {
    a;
  }
}
