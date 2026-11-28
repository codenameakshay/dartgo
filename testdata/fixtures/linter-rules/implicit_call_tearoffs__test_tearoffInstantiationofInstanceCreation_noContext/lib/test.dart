void f() {
  C()<int>;
}
class C {
  void call<T>(T arg) {}
}
