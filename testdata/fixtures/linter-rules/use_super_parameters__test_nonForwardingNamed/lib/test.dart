class A {
  A(int x, {int? foo});
}
class B extends A {
  B(int x, {int? foo}) : super(x, foo: 0);
}
