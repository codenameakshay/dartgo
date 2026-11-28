const foo = 0;

extension type E<@foo T>([@foo int it = foo]) {
  static const foo = 1;
}
