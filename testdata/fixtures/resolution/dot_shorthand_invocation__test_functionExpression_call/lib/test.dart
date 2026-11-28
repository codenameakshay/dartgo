class C {
  static C member() => C();
  C call() => this;
}

void main() {
  final C _ = .member()();
}
