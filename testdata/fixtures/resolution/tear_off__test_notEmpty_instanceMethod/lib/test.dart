class C {
  T f<T>(T x) => x;
}

int Function(int) test() {
  return new C().f;
}
