class C {
  void call<T, U>(T t, U u) {}
}

foo() {
  C()<int>;
}
