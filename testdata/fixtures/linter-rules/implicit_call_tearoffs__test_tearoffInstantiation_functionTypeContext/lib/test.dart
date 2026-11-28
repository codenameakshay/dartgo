void f(C c) {
  void Function(int) fn = c<int>;
}
class C {
  void call<T>(T arg) {}
}
