class C {
  static final C field = C();
}

extension CallC on C {
  C call() => this;
}

void main() {
  final C _ = .field();
}
