mixin M {
  abstract int x;
}
class A with M {
  @override
  int x = 2;
}
