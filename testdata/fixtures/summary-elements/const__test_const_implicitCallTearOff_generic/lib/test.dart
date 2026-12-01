class C {
  const C();
  T call<T>(T value) => value;
}
const int Function(int) f = C();
