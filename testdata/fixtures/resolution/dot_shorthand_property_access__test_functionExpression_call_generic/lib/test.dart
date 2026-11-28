class C {
  static final C field = C();
  C call<T>(T t) => this;
}

void main() {
  final C _ = .field<int>(1);
}
