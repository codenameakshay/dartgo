mixin A {
  set foo(_) {}
}
class B extends Object with A {
  static int get foo => 0;
}
