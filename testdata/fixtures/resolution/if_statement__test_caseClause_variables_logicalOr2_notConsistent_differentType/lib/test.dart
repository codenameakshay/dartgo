void f(Object? x) {
  if (x case int a || [double a] when a > 0) {
    a;
  }
}
