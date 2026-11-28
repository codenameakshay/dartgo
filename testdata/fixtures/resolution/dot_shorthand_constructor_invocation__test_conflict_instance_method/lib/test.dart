class A {
  final int val;
  A.value(this.val);
  A? value() => null; // Same name as constructor
}

void main() {
  A _ = .value(1);
}
