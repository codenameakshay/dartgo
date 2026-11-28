class A {
  A({required int n1, required int n2});
}
class B({required super.n1}) extends A {
  this : super(n2: 2);
}
