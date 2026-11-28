enum A {
  v(0);
  final int f;
}

augment enum A {;
  const A.named(this.f);
}
