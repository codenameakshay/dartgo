class A(this.a, this.b) {
  int a;
  int b;
}
class C(this.x, super.x) extends A {
  final int x;
}
