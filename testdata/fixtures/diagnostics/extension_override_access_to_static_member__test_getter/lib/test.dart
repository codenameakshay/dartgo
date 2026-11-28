extension E on String {
  static String get empty => '';
}
void f() {
  E('a').empty;
}
