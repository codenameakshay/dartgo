class C {
  static final C field = C();
  C call() => this;
}

void main() {
  final C _ = .field();
}
