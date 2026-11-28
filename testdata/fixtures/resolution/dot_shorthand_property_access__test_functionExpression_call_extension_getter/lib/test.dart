class C {
  static C get getter => C();
}

extension CallC on C {
  C call() => this;
}

void main() {
  final C _ = .getter();
}
