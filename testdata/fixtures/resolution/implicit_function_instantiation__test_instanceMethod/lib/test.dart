class C {
  T id<T>(T value) => value;
}
int Function(int) f(C c) => c.id;
