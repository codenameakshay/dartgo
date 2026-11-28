class A {
  A(int x, {int? y});
}
class B extends A {
  B(int x, {int? y}) : super(1, y: y);
}
