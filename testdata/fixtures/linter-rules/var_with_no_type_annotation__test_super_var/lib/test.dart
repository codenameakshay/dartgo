// @dart=3.12
class A {
  String? a;
  A(this.a);
}
class B extends A {
  B(var super.a);
}
