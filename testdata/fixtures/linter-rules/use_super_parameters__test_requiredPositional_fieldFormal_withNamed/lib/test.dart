class A {
  A(int x, {int? y});
}
class B extends A {
  B(this.z, {int? y}) : super(z, y: y);
  int z;
}
