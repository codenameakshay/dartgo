class A {
  int? _a;
  int? foo() {
    _a ??= 0;
    return _a;
  }
}
