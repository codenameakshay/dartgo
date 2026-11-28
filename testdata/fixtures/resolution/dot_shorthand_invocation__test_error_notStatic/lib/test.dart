class C {
  C foo() => C();
}

void main() {
  final C c = .foo();
  print(c);
}
