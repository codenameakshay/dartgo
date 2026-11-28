enum A {
  v;
  final int f;
}

augment enum A {;
  const A.named() : f = 0;
}
