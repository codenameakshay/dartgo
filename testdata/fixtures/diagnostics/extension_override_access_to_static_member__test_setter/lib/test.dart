extension E on String {
  static void set empty(String s) {}
}
void f() {
  E('a').empty = 'b';
}
