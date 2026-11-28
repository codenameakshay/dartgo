class A {
  final int val;
  A._(this.val);
  factory A.foo() => A._(1);
  A? foo() => A._(2); // Same name as constructor
}

void main() {
  A _ = .foo();
}
