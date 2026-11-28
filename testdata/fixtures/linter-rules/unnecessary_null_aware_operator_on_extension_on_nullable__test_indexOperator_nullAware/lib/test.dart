extension E on int? {
  String operator [](int i) => '';
}
void f(int? i) {
  i?[0];
}
