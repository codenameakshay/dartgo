class C {
  T call<T>(T t) => t;
}

foo() {
  C()<int>;
}
