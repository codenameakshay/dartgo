mixin class A {}
mixin class B {}
class C = Object with A, B;
enum E with C {
  v
}
