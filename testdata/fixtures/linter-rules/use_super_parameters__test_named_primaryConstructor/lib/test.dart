class A {
  const A({int? x, int? y});
}
class const B({int? x, int? y}) extends A {
  this : super(x: x, y: y);
}
