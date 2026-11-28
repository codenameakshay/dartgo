void f() {
  (() => '').g = 1;
}

extension on Function {
  set g(int value) {}
}
