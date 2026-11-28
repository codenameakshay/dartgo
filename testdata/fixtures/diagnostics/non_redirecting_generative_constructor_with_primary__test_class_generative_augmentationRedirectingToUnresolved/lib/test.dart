class C(int x) {
  C.named();
}

augment class C {
  augment C.named() : this.missing();
}
