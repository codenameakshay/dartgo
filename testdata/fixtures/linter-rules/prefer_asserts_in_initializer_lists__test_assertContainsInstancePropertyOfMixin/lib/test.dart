mixin M {
  var a;
}

class C with M {
  C() {
    assert(a != null);
  }
}
