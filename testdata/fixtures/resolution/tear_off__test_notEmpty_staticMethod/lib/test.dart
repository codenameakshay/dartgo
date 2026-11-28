class C {
  static T f<T>(T x) => x;
}

int Function(int) test() {
  return C.f;
}
