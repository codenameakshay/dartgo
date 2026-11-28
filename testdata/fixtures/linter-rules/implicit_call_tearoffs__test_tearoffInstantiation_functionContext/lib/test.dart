void f(C c) {
  Function fn = c<int>;
}
class C {
  void call<T>(T arg) {}
}
