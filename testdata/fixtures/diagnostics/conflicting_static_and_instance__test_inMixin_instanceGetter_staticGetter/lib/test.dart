mixin A {
  int get foo => 0;
}
class B extends Object with A {
  static int get foo => 0;
}
