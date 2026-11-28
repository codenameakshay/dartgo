extension E on int? {
  String operator [](int i) => '';
}
void f(int? i) {
  E(i)?[0];
}
