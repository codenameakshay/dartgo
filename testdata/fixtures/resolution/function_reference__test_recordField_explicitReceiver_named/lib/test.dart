void f(({T Function<T>(T) f1, String f2}) r) {
  int Function(int) v = r.f1;
}
