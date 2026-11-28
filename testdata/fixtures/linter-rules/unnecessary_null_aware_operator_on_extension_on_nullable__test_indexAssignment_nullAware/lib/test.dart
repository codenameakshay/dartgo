extension E on int? {
  void operator []=(int i, String v) {}
}
void f(int? i) {
  i?[0] = '';
}
