class C {
  static C member() => C();
  C call(int a) => this;
}

void main() {
  final C _ = .member()(1);
}
