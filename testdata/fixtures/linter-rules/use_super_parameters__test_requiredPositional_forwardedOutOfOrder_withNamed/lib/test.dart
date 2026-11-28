class A {
  A(int x, int y, {int? z});
}
class B extends A {
  B(int x, int y, {int? z}) : super(y, x, z: z);
}
