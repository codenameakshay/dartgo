// %before-language-feature: wildcard-variables

void f() {
  void _() {}
  int _(int _) => 42;
  String _(int _) => "42";
}
