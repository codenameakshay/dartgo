class A {
  int? _a;
  int? foo(bool b) {
    if (b) {
      _a = 0;
      return _a;
    } else {
      _a = 1;
      return _a;
    }
  }
}
