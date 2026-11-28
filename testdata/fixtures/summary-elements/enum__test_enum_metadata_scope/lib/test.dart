const foo = 0;

@foo
enum E<@foo T> {
  v;

  static const foo = 1;
  @foo
  void bar() {}
}
