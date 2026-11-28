const foo = 0;

enum E<@foo T>([@foo int x = foo]) {
  v;

  static const foo = 1;
}
