void f() {
  (() => '')[0];
}
extension on Function {
  int operator [](int i) => 0;
}
