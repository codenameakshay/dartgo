class C {
  static C member() => C();
  C call<T>(T t) => this;
}

void main() {
  final C _ = .member()<int>(1);
}
