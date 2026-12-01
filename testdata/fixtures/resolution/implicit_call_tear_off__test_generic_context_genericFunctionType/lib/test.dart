class C {
  T call<T>(T value) => value;
}
T Function<T>(T) f(C c) => c;
