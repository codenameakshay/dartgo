class A {
  A({required int? a, required int? b});
}
class B({required super.a}) extends A {
  this;
}
