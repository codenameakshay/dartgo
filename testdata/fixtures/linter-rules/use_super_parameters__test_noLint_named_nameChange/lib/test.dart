class A {
  A({int? x});
}
class B extends A {
  B({int? y}) : super(x: y);
}
