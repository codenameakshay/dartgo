mixin M {
  M.named() {}
}

void f() {
  new M.named();
}
