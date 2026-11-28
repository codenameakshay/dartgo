class A {
  A.named({required int a, required double b});
}

class B({
  required String o1,
  required super.a,
  required String o2,
  required super.b,
}) extends A {
  this : super.named();
}
