class A {
  final int value; // Same name as constructor
  A.value(this.value);
}

void main() {
  A _ = .value(1);
}
