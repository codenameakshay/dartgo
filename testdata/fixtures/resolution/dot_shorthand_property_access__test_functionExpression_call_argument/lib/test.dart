class C {
  static final C field = C();
  C call(int a) => this;
}

void main() {
  final C _ = .field(1);
}
