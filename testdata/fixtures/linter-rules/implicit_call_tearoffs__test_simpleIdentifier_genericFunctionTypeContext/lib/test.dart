void f(C c) {
  void Function<T>(T) fn = c;
}
class C {
  void call<T>(T arg) {}
}
