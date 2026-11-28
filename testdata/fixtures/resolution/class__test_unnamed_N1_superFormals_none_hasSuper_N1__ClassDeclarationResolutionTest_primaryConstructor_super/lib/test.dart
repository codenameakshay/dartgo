class A {
  A({required int n1});
}
class B() extends A {
  this : super(n1: 1);
}
