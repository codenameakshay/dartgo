extension type A.named(int it) {
  factory A();
}

augment extension type A.named(int it) {
  augment factory A() => A.named(0);
}

augment extension type A.named(int it) {
  augment factory A();
}
