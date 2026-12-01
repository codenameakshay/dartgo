class A {
  final int value;
  A(int? p1, int? p2);
  augment A(int? p1) : value = p2;
}
