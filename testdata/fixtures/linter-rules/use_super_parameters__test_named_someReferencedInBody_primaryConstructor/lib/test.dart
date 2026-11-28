class A {
  A({int? x, int? y});
}
class B({int? x, int? y}) extends A {
  this : super(x: x, y: y) {
    print(x);
  }
}
