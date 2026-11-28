mixin A {
  set foo(_) {}
}
class B extends Object with A {
  static void foo() {}
}
