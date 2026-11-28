class A {
  A(int p1, {required int n1});
}
class B({required super.n1}) extends A {
  this : super(0);
}
