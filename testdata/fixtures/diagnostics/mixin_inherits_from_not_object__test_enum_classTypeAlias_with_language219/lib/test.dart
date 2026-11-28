// @dart=2.19
class A {}
class B = Object with A;
enum E with B {
  v
}
