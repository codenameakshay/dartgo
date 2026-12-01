void f(void Function() a) {
  (a).call ??= () {};
}
