mixin M {
  num foo() => 0;
}
enum E with M {
  v;
  int foo();
}
