class C {
  static C member() => C();
}

extension CallC on C {
  C call() => this;
}

void main() {
  final C _ = .member()();
}
