extension E on int? {
  void operator []=(int i, String v) {}
}
void f(int? i) {
  E(i)?[0] = '';
}
