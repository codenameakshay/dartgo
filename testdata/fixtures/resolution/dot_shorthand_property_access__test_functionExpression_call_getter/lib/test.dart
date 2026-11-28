class C {
  static C get getter => C();
  C call() => this;
}

void main() {
  final C _ = .getter();
}
