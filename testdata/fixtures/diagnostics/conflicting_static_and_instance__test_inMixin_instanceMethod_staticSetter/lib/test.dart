mixin A {
  void foo() {}
}
class B extends Object with A {
  static set foo(_) {}
}
