class C {
  static C member() => C();
}

void main() {
  final C _ = .member()();
}
